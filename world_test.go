package main

import "testing"

func TestBlinkerOscillates(t *testing.T) {
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	// vertical blinker at (10,10)-(10,12)
	w.Set(10, 10, true)
	w.Set(10, 11, true)
	w.Set(10, 12, true)

	w.Step()
	// should be horizontal blinker at (9,11)-(11,11)
	for _, p := range [][2]int64{{9, 11}, {10, 11}, {11, 11}} {
		if !w.Get(p[0], p[1]) {
			t.Fatalf("after step 1: expected live at (%d,%d)", p[0], p[1])
		}
	}
	if w.Alive() != 3 {
		t.Fatalf("alive=%d, want 3", w.Alive())
	}

	w.Step()
	// back to vertical
	for _, p := range [][2]int64{{10, 10}, {10, 11}, {10, 12}} {
		if !w.Get(p[0], p[1]) {
			t.Fatalf("after step 2: expected live at (%d,%d)", p[0], p[1])
		}
	}
}

func TestBlinkerOnChunkBoundary(t *testing.T) {
	// Blinker straddling the boundary between chunks (0,0) and (1,0).
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	// horizontal at x=63,64,65 y=32 (crosses chunk boundary at x=63|64).
	w.Set(63, 32, true)
	w.Set(64, 32, true)
	w.Set(65, 32, true)
	w.Step()
	// should become vertical at x=64, y=31..33
	for _, p := range [][2]int64{{64, 31}, {64, 32}, {64, 33}} {
		if !w.Get(p[0], p[1]) {
			t.Fatalf("cross-chunk blinker: expected live at (%d,%d)", p[0], p[1])
		}
	}
}

func TestBlinkerAcrossNegativeOrigin(t *testing.T) {
	// Ensure negative coordinates work (arithmetic shift).
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	w.Set(-1, -1, true)
	w.Set(0, -1, true)
	w.Set(1, -1, true)
	w.Step()
	for _, p := range [][2]int64{{0, -2}, {0, -1}, {0, 0}} {
		if !w.Get(p[0], p[1]) {
			t.Fatalf("negative-coord blinker: expected live at (%d,%d)", p[0], p[1])
		}
	}
}

func TestGliderMoves(t *testing.T) {
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	// standard glider at origin
	for _, p := range [][2]int64{{1, 0}, {2, 1}, {0, 2}, {1, 2}, {2, 2}} {
		w.Set(p[0], p[1], true)
	}
	for i := 0; i < 4; i++ {
		w.Step()
	}
	// after 4 steps glider should have shifted by (+1, +1)
	want := [][2]int64{{2, 1}, {3, 2}, {1, 3}, {2, 3}, {3, 3}}
	for _, p := range want {
		if !w.Get(p[0], p[1]) {
			t.Fatalf("glider after 4 steps: expected live at (%d,%d)", p[0], p[1])
		}
	}
	if w.Alive() != 5 {
		t.Fatalf("alive=%d, want 5", w.Alive())
	}
}

func TestEmptyWorldStaysEmpty(t *testing.T) {
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	w.Step()
	if w.Alive() != 0 || len(w.chunks) != 0 {
		t.Fatalf("empty world should stay empty")
	}
}

func TestClearResets(t *testing.T) {
	r, _ := ParseRule("B3/S23")
	w := NewWorld(r)
	w.Set(5, 5, true)
	w.Step()
	w.Clear()
	if w.Alive() != 0 || w.Gen() != 0 || len(w.chunks) != 0 {
		t.Fatalf("clear failed: alive=%d gen=%d chunks=%d", w.Alive(), w.Gen(), len(w.chunks))
	}
}

func TestRuleParsing(t *testing.T) {
	r, err := ParseRule("B36/S23")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Birth[3] || !r.Birth[6] || r.Birth[4] {
		t.Fatal("Birth wrong")
	}
	if !r.Survive[2] || !r.Survive[3] || r.Survive[0] {
		t.Fatal("Survive wrong")
	}
	if r.Text != "B36/S23" {
		t.Fatalf("Text=%q", r.Text)
	}
}

func TestBrailleEncoding(t *testing.T) {
	// mask = 0b00000001 -> U+2801 (dot 1 only = top-left)
	if brailleRune(0b00000001) != 0x2801 {
		t.Fatal("mask 0x01 should be U+2801")
	}
	// mask all bits -> U+28FF
	if brailleRune(0xff) != 0x28ff {
		t.Fatal("mask 0xff should be U+28FF")
	}
}
