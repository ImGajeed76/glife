package main

// Sparse chunked infinite Game-of-Life world.
//
// Coordinate system: cells are addressed by (x, y) int64 world coordinates.
// Chunks of 64×64 cells are stored bit-packed in a map keyed by ChunkCoord.
// Only chunks that have contained life are kept in memory; empty chunks are
// garbage-collected after each Step.

const ChunkSize = 64
const chunkMask = ChunkSize - 1
const chunkShift = 6 // log2(ChunkSize)

type Chunk struct {
	// rows of ChunkSize bits, stored LSB-first per byte
	cells [ChunkSize][ChunkSize / 8]uint8
}

type ChunkCoord struct{ X, Y int32 }

type World struct {
	chunks map[ChunkCoord]*Chunk
	rule   Rule
	gen    uint64
	alive  int
}

func NewWorld(rule Rule) *World {
	return &World{
		chunks: make(map[ChunkCoord]*Chunk),
		rule:   rule,
	}
}

func (c *Chunk) get(x, y int) bool {
	return c.cells[y][x>>3]&(1<<(x&7)) != 0
}

func (c *Chunk) set(x, y int, v bool) {
	if v {
		c.cells[y][x>>3] |= 1 << (x & 7)
	} else {
		c.cells[y][x>>3] &^= 1 << (x & 7)
	}
}

func (c *Chunk) isEmpty() bool {
	for y := 0; y < ChunkSize; y++ {
		for b := 0; b < ChunkSize/8; b++ {
			if c.cells[y][b] != 0 {
				return false
			}
		}
	}
	return true
}

// worldToChunk converts world coord x to (chunkX, localX). Works for negatives
// because Go performs arithmetic right-shift on signed ints; e.g. -65 >> 6 = -2
// and -65 & 63 = 63.
func worldToChunk(x int64) (cx int32, lx int) {
	return int32(x >> chunkShift), int(x & chunkMask)
}

func (w *World) Get(x, y int64) bool {
	cx, lx := worldToChunk(x)
	cy, ly := worldToChunk(y)
	c := w.chunks[ChunkCoord{cx, cy}]
	if c == nil {
		return false
	}
	return c.get(lx, ly)
}

func (w *World) Set(x, y int64, v bool) {
	cx, lx := worldToChunk(x)
	cy, ly := worldToChunk(y)
	cc := ChunkCoord{cx, cy}
	c := w.chunks[cc]
	if c == nil {
		if !v {
			return
		}
		c = &Chunk{}
		w.chunks[cc] = c
	}
	was := c.get(lx, ly)
	c.set(lx, ly, v)
	switch {
	case !was && v:
		w.alive++
	case was && !v:
		w.alive--
	}
}

func (w *World) Clear() {
	w.chunks = make(map[ChunkCoord]*Chunk)
	w.gen = 0
	w.alive = 0
}

func (w *World) Gen() uint64 { return w.gen }
func (w *World) Alive() int  { return w.alive }
func (w *World) ChunkCount() int {
	return len(w.chunks)
}
func (w *World) Rule() Rule       { return w.rule }
func (w *World) SetRule(r Rule)   { w.rule = r }

// Step advances the world by one generation.
func (w *World) Step() {
	// 1. Build candidate set: every live chunk and its 8 neighbours.
	candidates := make(map[ChunkCoord]struct{}, len(w.chunks)*9)
	for cc := range w.chunks {
		for dy := int32(-1); dy <= 1; dy++ {
			for dx := int32(-1); dx <= 1; dx++ {
				candidates[ChunkCoord{cc.X + dx, cc.Y + dy}] = struct{}{}
			}
		}
	}

	// 2. Compute next state per candidate.
	next := make(map[ChunkCoord]*Chunk, len(candidates))
	alive := 0

	for cc := range candidates {
		// Load 3×3 chunk pointer cache.
		var neigh [3][3]*Chunk
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				neigh[dy+1][dx+1] = w.chunks[ChunkCoord{cc.X + int32(dx), cc.Y + int32(dy)}]
			}
		}

		// Skip trivial: if center and all 8 neighbours nil, nothing to do.
		allNil := true
		for dy := 0; dy < 3 && allNil; dy++ {
			for dx := 0; dx < 3 && allNil; dx++ {
				if neigh[dy][dx] != nil {
					allNil = false
				}
			}
		}
		if allNil {
			continue
		}

		var nc Chunk
		any := false
		center := neigh[1][1]

		for y := 0; y < ChunkSize; y++ {
			for x := 0; x < ChunkSize; x++ {
				n := countNeighbours(&neigh, x, y)
				var nowAlive bool
				if center != nil && center.get(x, y) {
					nowAlive = w.rule.Survive[n]
				} else {
					nowAlive = w.rule.Birth[n]
				}
				if nowAlive {
					nc.set(x, y, true)
					any = true
					alive++
				}
			}
		}
		if any {
			next[cc] = &nc
		}
	}

	w.chunks = next
	w.gen++
	w.alive = alive
}

// countNeighbours counts the 8 neighbours of local (x,y) in the center chunk of
// the 3×3 pointer cache. Handles crossing chunk boundaries.
func countNeighbours(neigh *[3][3]*Chunk, x, y int) int {
	n := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			cx, cy := 1, 1
			if nx < 0 {
				nx += ChunkSize
				cx = 0
			} else if nx >= ChunkSize {
				nx -= ChunkSize
				cx = 2
			}
			if ny < 0 {
				ny += ChunkSize
				cy = 0
			} else if ny >= ChunkSize {
				ny -= ChunkSize
				cy = 2
			}
			c := neigh[cy][cx]
			if c != nil && c.get(nx, ny) {
				n++
			}
		}
	}
	return n
}
