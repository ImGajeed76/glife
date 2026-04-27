package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/gdamore/tcell/v3"
)

// App bundles the mutable state that both the event loop and render code touch.
type App struct {
	World *World
	Rng   *rand.Rand

	Fps      int
	lastFps  int // remembered fps for toggle-resume
	Paused   bool

	CamX, CamY int64

	Density float64
	NoMouse bool

	// PixelMouse: terminal reports mouse position in pixels (via CSI ?1016h).
	// When true, CellWpx/CellHpx hold the per-cell pixel size used to resolve
	// the sub-cell (per-dot) position of the cursor.
	PixelMouse bool
	CellWpx    int
	CellHpx    int

	ShowHelp bool
	ShowGrid bool

	// drag state
	lastPaintActive bool
	lastPaintX      int64
	lastPaintY      int64

	screen  tcell.Screen
	fpsChan chan int
}

// tickEvent pokes the main event loop every 1/fps seconds so we can Step the
// world there instead of from the goroutine (avoids data races).
type tickEvent struct{ t time.Time }

func (e tickEvent) When() time.Time { return e.t }

func (a *App) paused() bool { return a.Paused || a.Fps == 0 }

func (a *App) setFps(n int) {
	if n < 0 {
		n = 0
	}
	if n > 120 {
		n = 120
	}
	a.Fps = n
	if n > 0 {
		a.lastFps = n
		a.Paused = false
	}
	a.fpsChan <- n
}

func (a *App) togglePause() {
	if a.paused() {
		if a.Fps == 0 {
			if a.lastFps == 0 {
				a.lastFps = 20
			}
			a.Fps = a.lastFps
		}
		a.Paused = false
		a.fpsChan <- a.Fps
	} else {
		a.Paused = true
		a.fpsChan <- 0
	}
}

func main() {
	os.Exit(run())
}

func run() int {
	var (
		fpsFlag          = flag.Int("fps", 20, "simulation ticks per second (0 = paused, max 120)")
		densityFlag      = flag.Float64("density", 0.3, "initial random density (0.0 - 1.0)")
		seedFlag         = flag.Int64("seed", 0, "random seed (0 = from clock)")
		patternFlag      = flag.String("pattern", "random", "initial pattern: random, empty, glider, gosper, acorn, rpentomino, pulsar")
		ruleFlag         = flag.String("rule", "B3/S23", "life-like rule string, e.g. B3/S23 or B36/S23")
		themeFlag        = flag.String("theme", "classic", "color theme: classic, matrix, neon, amber, mono")
		colorFlag        = flag.String("color", "", "custom fg hex for theme=mono, e.g. #ff88cc")
		camFlag          = flag.String("cam", "0,0", "initial camera position X,Y in world coords")
		noMouseFlag      = flag.Bool("no-mouse", false, "disable mouse input")
		noPixelMouseFlag = flag.Bool("no-pixel-mouse", false, "force cell-level mouse (disables sub-cell / per-dot precision)")
		cellSizeFlag     = flag.String("cell-size", "", "override cell pixel size WxH (e.g. 10x20) for pixel-mouse mode")
	)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "glife — Conway's Game of Life in the terminal")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Usage: glife [flags]")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "In-app keys: ? for help, SPACE pause, arrows/wasd control, q quit.")
	}
	flag.Parse()

	rule, err := ParseRule(*ruleFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}

	theme, err := themeByName(*themeFlag, *colorFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}

	var camX, camY int64
	if _, err := fmt.Sscanf(*camFlag, "%d,%d", &camX, &camY); err != nil {
		fmt.Fprintln(os.Stderr, "error: --cam expects X,Y format, got", *camFlag)
		return 2
	}

	seed := *seedFlag
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	app := &App{
		World:   NewWorld(rule),
		Rng:     rand.New(rand.NewSource(seed)),
		Fps:     *fpsFlag,
		lastFps: *fpsFlag,
		Paused:  *fpsFlag == 0,
		CamX:    camX,
		CamY:    camY,
		Density: *densityFlag,
		NoMouse: *noMouseFlag,
		fpsChan: make(chan int, 4),
	}
	if app.lastFps == 0 {
		app.lastFps = 10
	}
	if app.Fps < 0 {
		app.Fps = 0
	}
	if app.Fps > 120 {
		app.Fps = 120
	}

	// tcell setup (alt screen, mouse, raw mode are handled by Init()).
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	if err := screen.Init(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	defer func() {
		// Ensure terminal state restores even on panic.
		if r := recover(); r != nil {
			screen.Fini()
			panic(r)
		}
		screen.Fini()
	}()

	screen.SetStyle(tcell.StyleDefault.Foreground(theme.Fg).Background(theme.Bg))
	if !app.NoMouse {
		mouseFlags := []tcell.MouseFlags{tcell.MouseButtonEvents, tcell.MouseDragEvents}

		if !*noPixelMouseFlag {
			cellW, cellH, ok := 0, 0, false
			if *cellSizeFlag != "" {
				if _, err := fmt.Sscanf(*cellSizeFlag, "%dx%d", &cellW, &cellH); err == nil && cellW > 0 && cellH > 0 {
					ok = true
				} else {
					fmt.Fprintln(os.Stderr, "warning: --cell-size expects WxH with positive values, ignoring:", *cellSizeFlag)
				}
			}
			if !ok {
				cellW, cellH, ok = queryCellPixels()
			}
			if ok {
				app.PixelMouse = true
				app.CellWpx = cellW
				app.CellHpx = cellH
				mouseFlags = append(mouseFlags, tcell.MousePixelEvents)
			}
		}
		screen.EnableMouse(mouseFlags...)
	}
	screen.EnablePaste()
	screen.Clear()

	app.screen = screen

	// Seed initial pattern using the current viewport size.
	cols, rows := screen.Size()
	gridRows := rows - 1
	if gridRows < 1 {
		gridRows = 1
	}
	// Position presets near the viewport center.
	pw, ph := PatternBoundingBox(*patternFlag)
	originX := camX + int64(cols) - int64(pw)/2
	originY := camY + int64(gridRows*4)/2 - int64(ph)/2
	if err := PlacePattern(app.World, *patternFlag, originX, originY, camX, camY, cols, gridRows, app.Density, app.Rng); err != nil {
		screen.Fini()
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}

	renderer := NewRenderer(screen, theme)

	// Start sim-tick goroutine. It receives fps updates via fpsChan and pumps
	// tickEvents into the tcell event queue.
	done := make(chan struct{})
	go simLoop(screen, app.fpsChan, done)
	// Prime the sim-loop with the current fps (or 0 if paused).
	initialFps := app.Fps
	if app.Paused {
		initialFps = 0
	}
	app.fpsChan <- initialFps
	defer close(done)

	renderer.Draw(app)

	for {
		ev, ok := <-screen.EventQ()
		if !ok {
			return 0
		}
		switch ev := ev.(type) {
		case tickEvent:
			if !app.paused() {
				app.World.Step()
			}
			renderer.Draw(app)
		case *tcell.EventResize:
			screen.Sync()
			if app.PixelMouse {
				if cw, ch, ok := queryCellPixels(); ok {
					app.CellWpx = cw
					app.CellHpx = ch
				}
			}
			renderer.Draw(app)
		case *tcell.EventKey:
			if app.handleKey(ev) {
				return 0
			}
			renderer.Draw(app)
		case *tcell.EventMouse:
			app.handleMouse(ev)
			renderer.Draw(app)
		}
	}
}

// simLoop owns the simulation ticker. It restarts the ticker on fps updates
// and posts tickEvents into the tcell queue. fps <= 0 means "no ticks".
func simLoop(s tcell.Screen, fpsChan <-chan int, done <-chan struct{}) {
	var ticker *time.Ticker
	var tickC <-chan time.Time
	stopTicker := func() {
		if ticker != nil {
			ticker.Stop()
			ticker = nil
			tickC = nil
		}
	}
	defer stopTicker()

	for {
		select {
		case <-done:
			return
		case f := <-fpsChan:
			stopTicker()
			if f > 0 {
				ticker = time.NewTicker(time.Second / time.Duration(f))
				tickC = ticker.C
			}
		case <-tickC:
			select {
			case s.EventQ() <- tickEvent{t: time.Now()}:
			case <-done:
				return
			}
		}
	}
}
