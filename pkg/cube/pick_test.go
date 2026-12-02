package cube

import "testing"

func TestFacesGrassPriority(t *testing.T) {
	have := map[string]string{
		"grass_top":        MinigameBlocks + "grass_top.png",
		"grass_side":       MinigameBlocks + "grass_side.png",
		"grass_bottom":     MinigameBlocks + "grass_bottom.png",
		"dirt":             MinigameBlocks + "dirt.png",
		"cosmicgrass_top":  MinigameBlocks + "cosmicgrass_top.png",
		"cosmicgrass_side": MinigameBlocks + "cosmicgrass_side.png",
		"mogugrass_top":    MinigameBlocks + "mogugrass_top.png",
		"mogugrass_side":   MinigameBlocks + "mogugrass_side.png",
		"mogugrass_bottom": MinigameBlocks + "mogugrass_bottom.png",
	}

	gotGrass := Faces(have, "grass", "", "grass")
	wantGrass := [6]string{"grass_side", "grass_side", "grass_top", "dirt", "grass_side", "grass_side"}
	if gotGrass != wantGrass {
		t.Fatalf("grass got %+v want %+v", gotGrass, wantGrass)
	}

	gotCosmic := Faces(have, "cosmicgrass", "", "grass")
	wantCosmic := [6]string{"cosmicgrass_side", "cosmicgrass_side", "cosmicgrass_top", "dirt", "cosmicgrass_side", "cosmicgrass_side"}
	if gotCosmic != wantCosmic {
		t.Fatalf("cosmicgrass got %+v want %+v", gotCosmic, wantCosmic)
	}

	gotMogu := Faces(have, "mogugrass", "", "grass")
	wantMogu := [6]string{"mogugrass_side", "mogugrass_side", "mogugrass_top", "mogugrass_bottom", "mogugrass_side", "mogugrass_side"}
	if gotMogu != wantMogu {
		t.Fatalf("mogugrass got %+v want %+v", gotMogu, wantMogu)
	}

	gotFallback := Faces(have, "othergrass", "", "grass")
	if gotFallback != wantGrass {
		t.Fatalf("fallback grass got %+v want %+v", gotFallback, wantGrass)
	}
}

func TestFacesGlassNoWrongFallback(t *testing.T) {
	have := map[string]string{
		"glass":                MinigameBlocks + "glass.png",
		"glass_normal":         MinigameBlocks + "glass_normal.png",
		"glass_lamp_white":     MinigameBlocks + "glass_lamp_white.png",
		"glass_lamp_white_emi": MinigameBlocks + "glass_lamp_white_emi.png",
		"honey_crystal":        MinigameBlocks + "honey_crystal.png",
		"glass_old":            MinigameBlocks + "glass_old.png",
		"glass_old_edge":       MinigameBlocks + "glass_old_edge.png",
		"glass_old_mix":        MinigameBlocks + "glass_old_mix.png",
	}

	gotLamp := Faces(have, "glass_lamp_white", "", "glass")
	wantLamp := [6]string{"glass_lamp_white", "glass_lamp_white", "glass_lamp_white", "glass_lamp_white", "glass_lamp_white", "glass_lamp_white"}
	if gotLamp != wantLamp {
		t.Fatalf("glass_lamp_white got %+v want %+v", gotLamp, wantLamp)
	}

	gotHoney := Faces(have, "honey_crystal", "", "glass")
	wantHoney := [6]string{"honey_crystal", "honey_crystal", "honey_crystal", "honey_crystal", "honey_crystal", "honey_crystal"}
	if gotHoney != wantHoney {
		t.Fatalf("honey_crystal got %+v want %+v", gotHoney, wantHoney)
	}

	gotOld := Faces(have, "glass_old", "glass_old_edge", "glass")
	wantOld := [6]string{"glass_old_edge", "glass_old_edge", "glass_old", "glass_old", "glass_old_edge", "glass_old_edge"}
	if gotOld != wantOld {
		t.Fatalf("glass_old got %+v want %+v", gotOld, wantOld)
	}

	gotOldJunkT2 := Faces(have, "glass_old", "glass_old_mix", "glass")
	wantOldOnly := [6]string{"glass_old", "glass_old", "glass_old", "glass_old", "glass_old", "glass_old"}
	if gotOldJunkT2 != wantOldOnly {
		t.Fatalf("glass_old junk t2 got %+v want %+v", gotOldJunkT2, wantOldOnly)
	}

	edgeOnlyHave := map[string]string{
		"glass":          MinigameBlocks + "glass.png",
		"glass_normal":   MinigameBlocks + "glass_normal.png",
		"glass_old_edge": MinigameBlocks + "glass_old_edge.png",
	}
	gotEdgeOnly := Faces(edgeOnlyHave, "glass_old_top", "", "glass")
	wantEdgeOnly := [6]string{"glass_old_edge", "glass_old_edge", "glass_old_edge", "glass_old_edge", "glass_old_edge", "glass_old_edge"}
	if gotEdgeOnly != wantEdgeOnly {
		t.Fatalf("glass_old_top missing top got %+v want %+v", gotEdgeOnly, wantEdgeOnly)
	}
}
