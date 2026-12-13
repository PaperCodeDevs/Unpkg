package core

import (
	"encoding/hex"
	"strings"

	"github.com/PaperCodeDevs/Unpkg/pkg/index"
)

// AssetManager::CommonLoadAsset：云端条目返回内容 md5（hex，CDN 下载 key）与是否 LZ4 包装（flags bit0）
func (r *Reader) RemoteHash(name string) (string, bool, bool) {
	if r == nil {
		return "", false, false
	}
	if r.over != nil {
		if r.over.patch != nil {
			if _, ok := r.over.patch.entry(name); ok {
				return r.over.patch.RemoteHash(name)
			}
		}
		return r.over.base.RemoteHash(name)
	}
	rec, ok := r.entry(name)
	if !ok || !rec.Remote() {
		return "", false, false
	}
	return hex.EncodeToString(rec.Hash[:]), rec.Packed(), true
}

func (r *Reader) entry(name string) (index.AssetRec, bool) {
	if r == nil || r.idx == nil {
		return index.AssetRec{}, false
	}
	flag, ok := r.idx.ByName[name]
	if !ok {
		if alt, ok2 := r.lower[strings.ToLower(name)]; ok2 {
			flag, ok = r.idx.ByName[alt]
		}
	}
	if !ok || flag&0x80000000 != 0 || int(flag) >= len(r.idx.Files) {
		return index.AssetRec{}, false
	}
	return r.idx.Files[flag], true
}

// GUIDs 返回资产 GUID → 包内路径；块索引包取索引条目 +24 的 16 字节，engine_res 取对象头 GUID
func (r *Reader) GUIDs() map[[16]byte]string {
	out := map[[16]byte]string{}
	r.collectGUIDs(out)
	return out
}

func (r *Reader) collectGUIDs(out map[[16]byte]string) {
	if r == nil {
		return
	}
	if r.over != nil {
		r.over.base.collectGUIDs(out)
		if r.over.patch != nil {
			r.over.patch.collectGUIDs(out)
		}
		return
	}
	if r.idx != nil {
		var zero [16]byte
		for n, f := range r.idx.ByName {
			i := int(f)
			if i < 0 || i >= len(r.idx.Files) || r.idx.Files[i].GUID == zero {
				continue
			}
			out[r.idx.Files[i].GUID] = n
		}
		return
	}
	if !r.launcher.Engine() {
		return
	}
	for _, o := range r.EngineObjects() {
		raw, err := hex.DecodeString(o.ID)
		if err != nil || len(raw) != 16 {
			continue
		}
		var g [16]byte
		copy(g[:], raw)
		out[g] = o.Name
	}
}
