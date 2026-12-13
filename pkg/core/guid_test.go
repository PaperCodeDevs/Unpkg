package core

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkSelfGUID(t *testing.T, r *Reader, guids map[[16]byte]string) int {
	t.Helper()
	checked := 0
	for _, n := range r.Names("resources/minigame/entity/") {
		ext := strings.ToLower(filepath.Ext(n))
		if ext != ".prefab" && ext != ".mat" && ext != ".controller" {
			continue
		}
		b, err := r.Lookup(n)
		if err != nil || len(b) < 24 || binary.LittleEndian.Uint32(b) != 1 {
			continue
		}
		var self [16]byte
		copy(self[:], b[8:24])
		if got := guids[self]; got != n {
			t.Fatalf("%s 头 GUID %s 映射到 %q", n, hex.EncodeToString(self[:]), got)
		}
		checked++
	}
	return checked
}

func TestGUIDSelfMatch(t *testing.T) {
	_, r := testCommonRes(t)
	guids := r.GUIDs()
	if len(guids) < 100000 {
		t.Fatalf("guids %d", len(guids))
	}
	if n := checkSelfGUID(t, r, guids); n < 1000 {
		t.Fatalf("checked %d", n)
	}
}

func TestGUIDOverlay(t *testing.T) {
	r := testCommonOverlay(t)
	guids := r.GUIDs()
	if n := checkSelfGUID(t, r, guids); n < 1000 {
		t.Fatalf("checked %d", n)
	}
}

func TestGUIDEngine(t *testing.T) {
	dir := os.Getenv("MINIBOOT_GAMEDIR")
	if dir == "" {
		t.Skip("no MINIBOOT_GAMEDIR")
	}
	path := filepath.Join(dir, "engine_res.pkg")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("no %s", path)
	}
	p, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, err := OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := hex.DecodeString("7766e2ddba94f94496fd7c1b10f8fe10")
	var g [16]byte
	copy(g[:], raw)
	want := "materials/materialtemplate/particles/standard_particle_translucent.templatemat"
	if got := r.GUIDs()[g]; got != want {
		t.Fatalf("got %q", got)
	}
}
