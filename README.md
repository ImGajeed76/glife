# glife

Conway's Game of Life in your terminal. Infinite grid, Unicode Braille
rendering (2×4 pixels per character), and **sub-cell mouse drawing** — your
cursor resolves to the individual dot it's over, not the whole cell.

## Install

```
go install github.com/ImGajeed76/glife@latest
```

Requires Go 1.25+. The binary lands in `$(go env GOBIN)` (or `$(go env GOPATH)/bin`); make sure that's on your `PATH`.

Or build from source:

```
git clone https://github.com/ImGajeed76/glife
cd glife
go build -o glife ./...
```

## Run

```
glife                                       # random start, 20 fps
glife --pattern=gosper --fps=20 --theme=matrix
glife --fps=0 --pattern=empty               # start paused, draw with the mouse
```

## Controls

| key               | action                                |
| ----------------- | ------------------------------------- |
| `SPACE`           | pause / resume                        |
| `→`               | step one generation (while paused)    |
| `↑` / `↓`         | fps ±1 (Shift: ±10)                   |
| `w` `a` `s` `d`   | scroll camera (Shift: ×8)             |
| `h`               | camera → origin (0,0)                 |
| `r`               | randomize visible area                |
| `c`               | clear                                 |
| `g`               | toggle chunk-grid overlay             |
| `?`               | help overlay                          |
| `q` / `ESC`       | quit                                  |
| mouse left        | paint alive                           |
| mouse right       | erase                                 |

## Flags

```
--fps=N            Simulation ticks/sec (0 = paused, max 120). Default 20.
--density=F        Initial random density (0.0–1.0). Default 0.3.
--seed=N           Random seed (0 = from clock).
--pattern=NAME     random | empty | glider | gosper | acorn | rpentomino | pulsar
--rule=STR         Life-like rule (e.g. B3/S23, B36/S23). Default B3/S23.
--theme=NAME       classic | matrix | neon | amber | mono
--color=HEX        Custom fg hex for theme=mono, e.g. #ff88cc
--cam=X,Y          Initial camera position in world coords.
--no-mouse         Disable mouse input.
--no-pixel-mouse   Force cell-level mouse (disables sub-cell precision).
--cell-size=WxH    Override cell pixel size (e.g. 10x20).
```

## How it works

- **Infinite grid** via sparse chunking — 64×64 bit-packed chunks stored in a
  map, only live regions take memory. Cells at negative coordinates work
  thanks to arithmetic right-shift on signed ints.
- **Braille rendering** — each terminal cell = one Unicode Braille code point
  (U+2800–U+28FF) carrying 8 programmable dots arranged as 2 cols × 4 rows.
- **Sub-cell mouse** — `glife` enables the SGR-pixel mouse mode
  (`CSI ?1016h`) and queries the terminal's pixel-per-cell ratio via
  `TIOCGWINSZ`, so each click/drag resolves to the specific dot under the
  cursor. Supported terminals: Kitty, WezTerm, iTerm2, Konsole, recent xterm,
  VS Code integrated, Alacritty, Ghostty. Falls back to cell-level mouse
  (tmux, older terminals).

## tcell pixel mouse support

Sub-cell mouse precision relies on the `MousePixelEvents` flag in
[tcell](https://github.com/gdamore/tcell) v3, contributed upstream in
[gdamore/tcell#1077](https://github.com/gdamore/tcell/pull/1077). `glife`
previously carried a vendored fork; that fork has been removed and the
project now depends on upstream tcell directly.

## About

This project was written entirely by
[Claude](https://claude.com/) (Anthropic) — design, implementation, and
debugging — in a single chat session.

---

built with ♥ by [oliver](https://oseifert.ch)
