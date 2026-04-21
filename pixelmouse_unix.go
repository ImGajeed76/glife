//go:build unix

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// queryCellPixels asks the kernel for the terminal window size including its
// pixel dimensions (xpixel, ypixel) and divides by (col, row) to get the
// per-cell pixel ratio. Returns ok=false when the terminal doesn't report
// pixel sizes (ws.Xpixel/Ypixel == 0), which is common in tmux and older
// terminals.
func queryCellPixels() (cellW, cellH int, ok bool) {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0, 0, false
	}
	if ws.Xpixel == 0 || ws.Ypixel == 0 || ws.Col == 0 || ws.Row == 0 {
		return 0, 0, false
	}
	cw := int(ws.Xpixel) / int(ws.Col)
	ch := int(ws.Ypixel) / int(ws.Row)
	if cw <= 0 || ch <= 0 {
		return 0, 0, false
	}
	return cw, ch, true
}

// enablePixelMouse switches the terminal to SGR-pixel mouse reporting
// (CSI ? 1016 h). Events continue to follow the SGR format; only the X/Y
// values become pixel coordinates instead of cell coordinates.
func enablePixelMouse() {
	os.Stdout.Write([]byte("\x1b[?1016h"))
}

func disablePixelMouse() {
	os.Stdout.Write([]byte("\x1b[?1016l"))
}
