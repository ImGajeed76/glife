package main

import (
	"github.com/gdamore/tcell/v2"
)

// handleKey processes keyboard events. Returns true if the app should quit.
func (a *App) handleKey(ev *tcell.EventKey) bool {
	if a.ShowHelp {
		switch ev.Key() {
		case tcell.KeyEscape:
			a.ShowHelp = false
			return false
		}
		if ev.Rune() == '?' {
			a.ShowHelp = false
			return false
		}
		// still allow quit while help is shown
		if ev.Key() == tcell.KeyCtrlC {
			return true
		}
		if ev.Rune() == 'q' {
			return true
		}
		return false
	}

	shift := ev.Modifiers()&tcell.ModShift != 0

	switch ev.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		return true
	case tcell.KeyUp:
		step := 1
		if shift {
			step = 10
		}
		a.setFps(a.Fps + step)
		return false
	case tcell.KeyDown:
		step := 1
		if shift {
			step = 10
		}
		a.setFps(a.Fps - step)
		return false
	case tcell.KeyRight:
		if a.Paused {
			a.World.Step()
		}
		return false
	case tcell.KeyLeft:
		// reserved for future step-back
		return false
	}

	switch ev.Rune() {
	case ' ':
		a.togglePause()
	case 'q':
		return true
	case 'w':
		a.CamY -= 8
	case 'a':
		a.CamX -= 8
	case 's':
		a.CamY += 8
	case 'd':
		a.CamX += 8
	case 'W':
		a.CamY -= 64
	case 'A':
		a.CamX -= 64
	case 'S':
		a.CamY += 64
	case 'D':
		a.CamX += 64
	case 'h', 'H':
		a.CamX, a.CamY = 0, 0
	case 'r', 'R':
		a.randomizeViewport()
	case 'c', 'C':
		a.World.Clear()
	case 'g', 'G':
		a.ShowGrid = !a.ShowGrid
	case '?':
		a.ShowHelp = true
	}
	return false
}

// handleMouse processes mouse events, painting on drag with Bresenham
// interpolation so fast strokes remain contiguous. Resolution depends on mode:
// with PixelMouse active, we resolve the cursor to a single braille dot
// (per-cell: 2×4 dots); without, one mouse position paints one full 2×4 cell.
func (a *App) handleMouse(ev *tcell.EventMouse) {
	if a.NoMouse {
		return
	}
	px, py := ev.Position()
	wx, wy := a.mouseToWorld(px, py)

	btn := ev.Buttons()
	switch btn {
	case tcell.Button1:
		a.paintStroke(wx, wy, true)
	case tcell.Button2, tcell.Button3:
		a.paintStroke(wx, wy, false)
	case tcell.ButtonNone:
		a.lastPaintActive = false
	}
}

// mouseToWorld maps a mouse event's reported position to a world dot coord.
// In pixel-mouse mode the input is absolute pixels; otherwise it's cell
// coords and we align to the top-left dot of the 2×4 block.
func (a *App) mouseToWorld(px, py int) (int64, int64) {
	if a.PixelMouse && a.CellWpx > 0 && a.CellHpx > 0 {
		cellX := px / a.CellWpx
		cellY := py / a.CellHpx
		subX := px - cellX*a.CellWpx // 0..CellWpx-1
		subY := py - cellY*a.CellHpx // 0..CellHpx-1
		dotX := (subX * 2) / a.CellWpx
		dotY := (subY * 4) / a.CellHpx
		if dotX < 0 {
			dotX = 0
		} else if dotX > 1 {
			dotX = 1
		}
		if dotY < 0 {
			dotY = 0
		} else if dotY > 3 {
			dotY = 3
		}
		return a.CamX + int64(cellX)*2 + int64(dotX),
			a.CamY + int64(cellY)*4 + int64(dotY)
	}
	return a.CamX + int64(px)*2, a.CamY + int64(py)*4
}

// paintStroke writes a single dot at (wx, wy) and, for drag continuations,
// interpolates a Bresenham line between the previous and current dot to avoid
// gaps when the cursor moves quickly.
func (a *App) paintStroke(wx, wy int64, alive bool) {
	put := func(x, y int64) { a.World.Set(x, y, alive) }
	if a.lastPaintActive {
		drawLine(a.lastPaintX, a.lastPaintY, wx, wy, put)
	} else {
		put(wx, wy)
	}
	a.lastPaintActive = true
	a.lastPaintX, a.lastPaintY = wx, wy
}

// drawLine traces a line between (x0,y0) and (x1,y1) with Bresenham's algorithm.
func drawLine(x0, y0, x1, y1 int64, put func(x, y int64)) {
	dx := abs64(x1 - x0)
	dy := -abs64(y1 - y0)
	var sx, sy int64 = 1, 1
	if x0 >= x1 {
		sx = -1
	}
	if y0 >= y1 {
		sy = -1
	}
	err := dx + dy
	for {
		put(x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// randomizeViewport fills the currently visible area with random cells using
// the app's configured density and RNG.
func (a *App) randomizeViewport() {
	a.World.Clear()
	cols, rows := a.screen.Size()
	fillRandom(a.World, a.CamX, a.CamY, cols, rows-1, a.Density, a.Rng)
}

