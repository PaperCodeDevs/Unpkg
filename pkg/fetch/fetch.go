package fetch

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const stateName = "state.json"

type LocalState struct {
	Type     string `json:"type"`
	Base     string `json:"base"`
	BaseVer  int64  `json:"base_ver"`
	Patch    string `json:"patch,omitempty"`
	PatchVer int64  `json:"patch_ver"`
}

type State struct {
	FetchedAt time.Time    `json:"fetched_at"`
	Entries   []LocalState `json:"entries"`
}

func (s State) Find(kind string) (LocalState, bool) {
	for _, e := range s.Entries {
		if e.Type == kind {
			return e, true
		}
	}
	return LocalState{}, false
}

func abs(root, rel string) string {
	if rel == "" {
		return ""
	}
	if !filepath.IsAbs(rel) {
		rel = filepath.Join(root, filepath.FromSlash(rel))
	}
	rel = filepath.Clean(rel)
	r, err := filepath.Rel(root, rel)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return ""
	}
	return rel
}

func Load(root string) (State, error) {
	if root == "" {
		root = CacheDir()
	}
	raw, err := os.ReadFile(filepath.Join(root, stateName))
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		return State{}, err
	}
	ok := s.Entries[:0]
	for _, e := range s.Entries {
		if !knownKind(e.Type) {
			continue
		}
		e.Base = abs(root, e.Base)
		e.Patch = abs(root, e.Patch)
		ok = append(ok, e)
	}
	s.Entries = ok
	return s, nil
}

func knownKind(t string) bool {
	for _, k := range Kinds {
		if k.Type == t {
			return true
		}
	}
	return false
}

func rel(root, p string) string {
	if p == "" {
		return ""
	}
	if r, err := filepath.Rel(root, p); err == nil {
		return filepath.ToSlash(r)
	}
	return p
}

func save(root string, s State) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	out := State{FetchedAt: s.FetchedAt, Entries: make([]LocalState, len(s.Entries))}
	for i, e := range s.Entries {
		e.Base = rel(root, e.Base)
		e.Patch = rel(root, e.Patch)
		out.Entries[i] = e
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(root, stateName+".part")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(root, stateName))
}

type Options struct {
	Root     string
	BaseURL  string
	Client   *http.Client
	SeedDirs []string
	Kinds    []string
}

func Sync(ctx context.Context, opt Options) (State, error) {
	entries, err := Fetch(ctx, opt.Client, opt.BaseURL)
	if err != nil {
		return State{}, err
	}
	if len(opt.Kinds) > 0 {
		keep := map[string]bool{}
		for _, k := range opt.Kinds {
			keep[k] = true
		}
		filtered := entries[:0]
		for _, e := range entries {
			if keep[e.Type] {
				filtered = append(filtered, e)
			}
		}
		entries = filtered
	}
	root := opt.Root
	if root == "" {
		root = CacheDir()
	}
	seeds := opt.SeedDirs
	if seeds == nil {
		seeds = DefaultSeedDirs()
	}
	locals, err := Ensure(ctx, opt.Client, root, entries, seeds)
	if err != nil {
		return State{}, err
	}
	st := State{FetchedAt: time.Now(), Entries: make([]LocalState, 0, len(locals))}
	if prev, err := Load(root); err == nil {
		for _, e := range prev.Entries {
			if !hasType(locals, e.Type) {
				st.Entries = append(st.Entries, e)
			}
		}
	}
	for _, l := range locals {
		st.Entries = append(st.Entries, LocalState{
			Type: l.Type, Base: l.Base, BaseVer: l.BaseVer, Patch: l.Patch, PatchVer: l.PatchVer,
		})
	}
	sort.Slice(st.Entries, func(i, j int) bool { return st.Entries[i].Type < st.Entries[j].Type })
	if err := save(root, st); err != nil {
		return State{}, err
	}
	prune(root, st)
	return st, nil
}

func hasType(ls []Local, t string) bool {
	for _, l := range ls {
		if l.Type == t {
			return true
		}
	}
	return false
}

func prune(root string, st State) {
	keep := map[string]bool{}
	for _, e := range st.Entries {
		for _, p := range []string{e.Base, e.Patch} {
			if a := abs(root, p); a != "" {
				keep[a] = true
			}
		}
	}
	seen := map[string]bool{}
	for _, e := range st.Entries {
		dir := filepath.Join(root, e.Type)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range ents {
			name := strings.ToLower(f.Name())
			if f.IsDir() || !strings.HasSuffix(name, ".pkg") {
				continue
			}
			p := filepath.Join(dir, f.Name())
			if keep[filepath.Clean(p)] {
				continue
			}
			os.Remove(p)
		}
	}
}

func DefaultSeedDirs() []string {
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return nil
	}
	return []string{
		filepath.Join(appdata, "miniworddata110", "pkg_assets"),
		filepath.Join(appdata, "miniworddata121", "pkg_assets"),
	}
}
