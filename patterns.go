package main

import (
	"fmt"
	"math/rand"
)

// A pattern is a list of (x, y) offsets of live cells relative to its anchor.
type Pattern struct {
	Name        string
	W, H        int
	Cells       [][2]int
}

var patterns = map[string]Pattern{
	"glider": {
		Name: "glider", W: 3, H: 3,
		Cells: [][2]int{{1, 0}, {2, 1}, {0, 2}, {1, 2}, {2, 2}},
	},
	"rpentomino": {
		Name: "r-pentomino", W: 3, H: 3,
		Cells: [][2]int{{1, 0}, {2, 0}, {0, 1}, {1, 1}, {1, 2}},
	},
	"acorn": {
		Name: "acorn", W: 7, H: 3,
		Cells: [][2]int{{1, 0}, {3, 1}, {0, 2}, {1, 2}, {4, 2}, {5, 2}, {6, 2}},
	},
	"pulsar": {
		Name: "pulsar", W: 13, H: 13,
		Cells: [][2]int{
			{2, 0}, {3, 0}, {4, 0}, {8, 0}, {9, 0}, {10, 0},
			{0, 2}, {5, 2}, {7, 2}, {12, 2},
			{0, 3}, {5, 3}, {7, 3}, {12, 3},
			{0, 4}, {5, 4}, {7, 4}, {12, 4},
			{2, 5}, {3, 5}, {4, 5}, {8, 5}, {9, 5}, {10, 5},
			{2, 7}, {3, 7}, {4, 7}, {8, 7}, {9, 7}, {10, 7},
			{0, 8}, {5, 8}, {7, 8}, {12, 8},
			{0, 9}, {5, 9}, {7, 9}, {12, 9},
			{0, 10}, {5, 10}, {7, 10}, {12, 10},
			{2, 12}, {3, 12}, {4, 12}, {8, 12}, {9, 12}, {10, 12},
		},
	},
	"gosper": {
		Name: "gosper glider gun", W: 36, H: 9,
		Cells: [][2]int{
			{24, 0},
			{22, 1}, {24, 1},
			{12, 2}, {13, 2}, {20, 2}, {21, 2}, {34, 2}, {35, 2},
			{11, 3}, {15, 3}, {20, 3}, {21, 3}, {34, 3}, {35, 3},
			{0, 4}, {1, 4}, {10, 4}, {16, 4}, {20, 4}, {21, 4},
			{0, 5}, {1, 5}, {10, 5}, {14, 5}, {16, 5}, {17, 5}, {22, 5}, {24, 5},
			{10, 6}, {16, 6}, {24, 6},
			{11, 7}, {15, 7},
			{12, 8}, {13, 8},
		},
	},
}

// PlacePattern writes the named pattern into the world with its top-left at
// (originX, originY). "random" and "empty" are special.
func PlacePattern(w *World, name string, originX, originY int64, vx, vy int64, vw, vh int, density float64, rng *rand.Rand) error {
	switch name {
	case "empty":
		return nil
	case "random":
		fillRandom(w, vx, vy, vw, vh, density, rng)
		return nil
	}
	p, ok := patterns[name]
	if !ok {
		return fmt.Errorf("unknown pattern %q", name)
	}
	for _, c := range p.Cells {
		w.Set(originX+int64(c[0]), originY+int64(c[1]), true)
	}
	return nil
}

// fillRandom sets cells alive at given density in the rectangular viewport.
func fillRandom(w *World, x0, y0 int64, cols, rows int, density float64, rng *rand.Rand) {
	// viewport is cols×rows terminal cells; braille gives 2×4 pixels per cell.
	pxW := int64(cols) * 2
	pxH := int64(rows) * 4
	for dy := int64(0); dy < pxH; dy++ {
		for dx := int64(0); dx < pxW; dx++ {
			if rng.Float64() < density {
				w.Set(x0+dx, y0+dy, true)
			}
		}
	}
}

// PatternBoundingBox returns (w, h) in world cells for a named preset, or
// (0, 0) if unknown/non-positional.
func PatternBoundingBox(name string) (int, int) {
	p, ok := patterns[name]
	if !ok {
		return 0, 0
	}
	return p.W, p.H
}
