package main

import (
	"fmt"

	"github.com/gdamore/tcell/v3"
)

// Braille bit layout for Unicode block U+2800..U+28FF.
// dot offsets (col, row) within a 2×4 braille cell and their bit index:
//
//   (0,0)=0  (1,0)=3
//   (0,1)=1  (1,1)=4
//   (0,2)=2  (1,2)=5
//   (0,3)=6  (1,3)=7
var brailleBit = [4][2]uint8{
	{0, 3},
	{1, 4},
	{2, 5},
	{6, 7},
}

func brailleRune(mask uint8) rune {
	return rune(0x2800) | rune(mask)
}

type Renderer struct {
	screen tcell.Screen
	theme  Theme
}

func NewRenderer(s tcell.Screen, t Theme) *Renderer {
	return &Renderer{screen: s, theme: t}
}

func (r *Renderer) Theme() Theme   { return r.theme }
func (r *Renderer) SetTheme(t Theme) { r.theme = t }

// Draw renders the world, grid overlay, status line and optional help overlay.
func (r *Renderer) Draw(app *App) {
	r.screen.Clear()
	cols, rows := r.screen.Size()
	gridRows := rows - 1
	if gridRows < 1 {
		gridRows = 1
	}

	styleCell := tcell.StyleDefault.Foreground(r.theme.Fg).Background(r.theme.Bg)
	styleGrid := tcell.StyleDefault.Foreground(r.theme.Accent).Background(r.theme.Bg)

	camX, camY := app.CamX, app.CamY

	// Paint the viewport background first so empty cells don't show terminal default.
	for cy := 0; cy < gridRows; cy++ {
		for cx := 0; cx < cols; cx++ {
			r.screen.SetContent(cx, cy, ' ', nil, styleCell)
		}
	}

	// Render world cells as braille.
	for cy := 0; cy < gridRows; cy++ {
		for cx := 0; cx < cols; cx++ {
			var mask uint8
			bx := camX + int64(cx)*2
			by := camY + int64(cy)*4
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					if app.World.Get(bx+int64(dx), by+int64(dy)) {
						mask |= 1 << brailleBit[dy][dx]
					}
				}
			}
			if mask != 0 {
				r.screen.SetContent(cx, cy, brailleRune(mask), nil, styleCell)
			}
		}
	}

	if app.ShowGrid {
		r.drawChunkGrid(cols, gridRows, camX, camY, styleGrid)
	}

	r.drawStatus(app, cols, rows-1)

	if app.ShowHelp {
		r.drawHelp(cols, gridRows)
	}

	r.screen.Show()
}

func (r *Renderer) drawChunkGrid(cols, rows int, camX, camY int64, style tcell.Style) {
	// Chunk boundaries fall at world coords that are multiples of ChunkSize.
	// Convert to terminal cells: dividing by 2 (x) / 4 (y).
	for cx := 0; cx < cols; cx++ {
		wx := camX + int64(cx)*2
		// any braille column inside this cell crosses a chunk boundary?
		if wx%ChunkSize == 0 || (wx+1)%ChunkSize == 0 {
			for cy := 0; cy < rows; cy++ {
				r.screen.SetContent(cx, cy, '│', nil, style)
			}
		}
	}
	for cy := 0; cy < rows; cy++ {
		wy := camY + int64(cy)*4
		for dy := int64(0); dy < 4; dy++ {
			if (wy+dy)%ChunkSize == 0 {
				for cx := 0; cx < cols; cx++ {
					r.screen.SetContent(cx, cy, '─', nil, style)
				}
				break
			}
		}
	}
}

func (r *Renderer) drawStatus(app *App, cols, row int) {
	style := tcell.StyleDefault.Foreground(r.theme.Bg).Background(r.theme.Fg).Bold(true)

	state := "▶"
	if app.paused() {
		state = "⏸"
	}
	fps := app.Fps
	if app.paused() {
		fps = 0
	}

	mouseTag := ""
	if app.NoMouse {
		mouseTag = " │ mouse off"
	} else if app.PixelMouse {
		mouseTag = fmt.Sprintf(" │ pixel %dx%d", app.CellWpx, app.CellHpx)
	} else {
		mouseTag = " │ cell"
	}
	left := fmt.Sprintf(" glife │ gen %d │ alive %d │ chunks %d │ cam (%d,%d) │ %d fps %s │ %s%s ",
		app.World.Gen(), app.World.Alive(), app.World.ChunkCount(),
		app.CamX, app.CamY, fps, state, app.World.Rule().Text, mouseTag)
	right := " ? help  q quit "

	// Fill the whole row with spaces in status style first.
	for x := 0; x < cols; x++ {
		r.screen.SetContent(x, row, ' ', nil, style)
	}

	// Write left part, clip if too long.
	x := 0
	for _, ch := range left {
		if x >= cols {
			break
		}
		r.screen.SetContent(x, row, ch, nil, style)
		x++
	}

	// Write right part at the very right if there's space.
	if len(right) < cols-x-1 {
		startX := cols - len([]rune(right))
		for i, ch := range right {
			r.screen.SetContent(startX+i, row, ch, nil, style)
		}
	}
}

func (r *Renderer) drawHelp(cols, rows int) {
	lines := []string{
		"  glife — Conway's Game of Life  ",
		"",
		"  SPACE      pause / resume",
		"  →          step 1 gen (when paused)",
		"  ↑ / ↓      fps ±1   (Shift: ±10)",
		"  w a s d    scroll camera (Shift: ×8)",
		"  h          cam → origin (0,0)",
		"  r          randomize viewport",
		"  c          clear",
		"  g          toggle chunk grid",
		"  ?          toggle this help",
		"  q / ESC    quit",
		"",
		"  mouse left   paint alive",
		"  mouse right  erase",
		"",
		"  press ? or ESC to close",
	}
	w := 0
	for _, l := range lines {
		if n := len([]rune(l)); n > w {
			w = n
		}
	}
	w += 4
	h := len(lines) + 2
	if w > cols {
		w = cols
	}
	if h > rows {
		h = rows
	}
	x0 := (cols - w) / 2
	y0 := (rows - h) / 2
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}

	boxStyle := tcell.StyleDefault.Foreground(r.theme.Fg).Background(r.theme.Bg).Bold(true)
	borderStyle := tcell.StyleDefault.Foreground(r.theme.Accent).Background(r.theme.Bg)

	// fill
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r.screen.SetContent(x0+x, y0+y, ' ', nil, boxStyle)
		}
	}
	// border
	for x := 0; x < w; x++ {
		r.screen.SetContent(x0+x, y0, tcell.RuneHLine, nil, borderStyle)
		r.screen.SetContent(x0+x, y0+h-1, tcell.RuneHLine, nil, borderStyle)
	}
	for y := 0; y < h; y++ {
		r.screen.SetContent(x0, y0+y, tcell.RuneVLine, nil, borderStyle)
		r.screen.SetContent(x0+w-1, y0+y, tcell.RuneVLine, nil, borderStyle)
	}
	r.screen.SetContent(x0, y0, tcell.RuneULCorner, nil, borderStyle)
	r.screen.SetContent(x0+w-1, y0, tcell.RuneURCorner, nil, borderStyle)
	r.screen.SetContent(x0, y0+h-1, tcell.RuneLLCorner, nil, borderStyle)
	r.screen.SetContent(x0+w-1, y0+h-1, tcell.RuneLRCorner, nil, borderStyle)

	// text
	for i, l := range lines {
		y := y0 + 1 + i
		if y >= y0+h-1 {
			break
		}
		x := x0 + 2
		for _, ch := range l {
			if x >= x0+w-1 {
				break
			}
			r.screen.SetContent(x, y, ch, nil, boxStyle)
			x++
		}
	}
}
