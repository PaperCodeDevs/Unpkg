package core

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/PaperCodeDevs/Unpkg/pkg/index"
	"github.com/PaperCodeDevs/Unpkg/pkg/lz4"
)

type Reader struct {
	data       []byte
	src        io.ReaderAt
	srcOff     int64
	idx        *index.Table
	launcher   *index.Launcher
	over       *overlayPair
	alt        *Reader
	cache      map[int][]byte
	cacheBytes int
	bases      map[string]string
	lower      map[string]string
	mu         sync.Mutex
}

const blockCacheMaxBytes = lz4.MaxUncomp

func OpenReader(p *Pkg) (*Reader, error) {
	if p == nil {
		return nil, fmt.Errorf("nil pkg")
	}
	plain, err := index.Decode(p.Index)
	if err != nil {
		return nil, err
	}
	idx, err := index.Parse(plain)
	if err == nil {
		sum := idx.CompAt[len(idx.CompAt)-1]
		if sum == uint64(len(p.Data)) {
			r := newIndexReader(idx)
			r.data = p.Data
			return r, nil
		}
	}
	lx, err := index.ParseMaterial(plain, p.Data)
	if err != nil {
		lx, err = index.ParseEngine(plain, p.Data)
	}
	if err != nil {
		lx, err = index.ParseLauncher(plain, len(p.Data))
	}
	if err != nil {
		return nil, err
	}
	r := &Reader{data: p.Data, launcher: lx, lower: map[string]string{}}
	for n := range lx.ByName {
		k := strings.ToLower(n)
		if _, ok := r.lower[k]; !ok {
			r.lower[k] = n
		}
	}
	return r, nil
}

func (r *Reader) Lookup(name string) ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("nil reader")
	}
	if r.over != nil {
		return r.over.lookup(name)
	}
	if r.launcher != nil {
		if alt, ok := r.lower[strings.ToLower(name)]; ok {
			name = alt
		}
		return r.launcher.Lookup(r.data, name)
	}
	if r.idx == nil {
		return nil, fmt.Errorf("nil reader")
	}
	flag, ok := r.idx.ByName[name]
	if !ok {
		if alt, ok2 := r.lower[strings.ToLower(name)]; ok2 {
			flag, ok = r.idx.ByName[alt]
		}
	}
	if !ok {
		return nil, fmt.Errorf("not found: %s", name)
	}
	if flag&0x80000000 != 0 {
		i := int(flag & 0x7fffffff)
		if i < 0 || i >= len(r.idx.Streams) {
			return nil, fmt.Errorf("bad stream %d", i)
		}
		rec := r.idx.Streams[i]
		return r.read(rec.Flags>>6, rec.Off, rec.Size)
	}
	i := int(flag)
	if i < 0 || i >= len(r.idx.Files) {
		return nil, fmt.Errorf("bad index %d", i)
	}
	rec := r.idx.Files[i]
	return r.read(rec.BlockIndex(), rec.Off, rec.Size)
}

func (r *Reader) Names(prefix string) []string {
	out := make([]string, 0)
	if r == nil {
		return out
	}
	if r.over != nil {
		return r.over.names(prefix)
	}
	if r.launcher != nil {
		return r.launcher.Names(prefix)
	}
	if r.idx == nil {
		return out
	}
	for n := range r.idx.ByName {
		if prefix == "" || strings.HasPrefix(n, prefix) {
			out = append(out, n)
		}
	}
	return out
}

func (r *Reader) ConcatPlain() ([]byte, error) {
	if r == nil || r.idx == nil {
		return nil, fmt.Errorf("nil reader")
	}
	var n uint64
	for i := range r.idx.Stor {
		n += uint64(r.idx.Stor[i].Uncomp)
	}
	if n > lz4.ConcatMaxBytes {
		return nil, fmt.Errorf("concat size %d", n)
	}
	out := make([]byte, 0, n)
	for i := range r.idx.Stor {
		b, err := r.blockPlain(i)
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

func (r *Reader) read(block uint32, off uint32, size uint32) ([]byte, error) {
	if size == 0 {
		return nil, fmt.Errorf("empty")
	}
	if uint64(size) > uint64(lz4.MaxUncomp) {
		return nil, fmt.Errorf("size %d", size)
	}
	out := make([]byte, 0, size)
	pos := uint64(off)
	left := uint64(size)
	bi := int(block)
	for left > 0 {
		if bi < 0 || bi >= len(r.idx.Stor) {
			return nil, fmt.Errorf("block %d", bi)
		}
		start := r.idx.UncompAt[bi]
		end := r.idx.UncompAt[bi+1]
		if pos < start || pos >= end {
			bi = r.blockAt(pos)
			if bi < 0 {
				return nil, fmt.Errorf("off %d not in stor", pos)
			}
			start = r.idx.UncompAt[bi]
			end = r.idx.UncompAt[bi+1]
		}
		plain, err := r.blockPlain(bi)
		if err != nil {
			return nil, err
		}
		local := int(pos - start)
		n := int(end - pos)
		if uint64(n) > left {
			n = int(left)
		}
		if local < 0 || local+n > len(plain) {
			return nil, fmt.Errorf("slice block %d local %d n %d plain %d", bi, local, n, len(plain))
		}
		out = append(out, plain[local:local+n]...)
		pos += uint64(n)
		left -= uint64(n)
		bi++
	}
	return out, nil
}

func (r *Reader) blockAt(pos uint64) int {
	for i := 0; i < len(r.idx.Stor); i++ {
		if pos >= r.idx.UncompAt[i] && pos < r.idx.UncompAt[i+1] {
			return i
		}
	}
	return -1
}

func (r *Reader) blockPlain(i int) ([]byte, error) {
	r.mu.Lock()
	if b, ok := r.cache[i]; ok {
		r.mu.Unlock()
		return b, nil
	}
	r.mu.Unlock()
	plain, err := r.decodeBlock(i)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	if b, ok := r.cache[i]; ok {
		r.mu.Unlock()
		return b, nil
	}
	if r.cache != nil {
		n := len(plain)
		if r.cacheBytes+n > blockCacheMaxBytes {
			r.cache = map[int][]byte{}
			r.cacheBytes = 0
		}
		if n <= blockCacheMaxBytes {
			r.cache[i] = plain
			r.cacheBytes += n
		}
	}
	r.mu.Unlock()
	return plain, nil
}

func (r *Reader) DropCache() {
	if r == nil {
		return
	}
	r.mu.Lock()
	if r.cache != nil {
		r.cache = map[int][]byte{}
		r.cacheBytes = 0
	}
	r.mu.Unlock()
	if r.over != nil {
		r.over.base.DropCache()
		r.over.patch.DropCache()
	}
}

func (r *Reader) blockPeek(i int) ([]byte, error) {
	r.mu.Lock()
	b, ok := r.cache[i]
	r.mu.Unlock()
	if ok {
		return b, nil
	}
	return r.decodeBlock(i)
}

func (r *Reader) decodeBlock(i int) ([]byte, error) {
	st := r.idx.Stor[i]
	if uint64(st.Uncomp) > uint64(lz4.MaxUncomp) {
		return nil, fmt.Errorf("uncomp %d", st.Uncomp)
	}
	cs := r.idx.CompAt[i]
	ce := cs + uint64(st.Comp)
	var raw []byte
	if r.src != nil {
		raw = make([]byte, st.Comp)
		if _, err := r.src.ReadAt(raw, r.srcOff+int64(cs)); err != nil {
			return nil, fmt.Errorf("comp block %d: %w", i, err)
		}
	} else {
		if ce > uint64(len(r.data)) {
			return nil, fmt.Errorf("comp slice %d", i)
		}
		raw = r.data[cs:ce]
	}
	var plain []byte
	var err error
	if st.Comp == st.Uncomp {
		plain = append([]byte(nil), raw...)
	} else {
		if st.Uncomp == 0 || !lz4.RatioOK(uint64(st.Comp), uint64(st.Uncomp)) {
			return nil, fmt.Errorf("uncomp ratio %d/%d", st.Uncomp, st.Comp)
		}
		plain, err = lz4.Decompress(raw, int(st.Uncomp))
		if err != nil {
			return nil, err
		}
	}
	if len(plain) != int(st.Uncomp) {
		return nil, fmt.Errorf("uncomp %d got %d", st.Uncomp, len(plain))
	}
	return plain, nil
}
