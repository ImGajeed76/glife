package main

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

type Theme struct {
	Name   string
	Fg     tcell.Color
	Bg     tcell.Color
	Accent tcell.Color // e.g. grid overlay
}

var themes = map[string]Theme{
	"classic": {Name: "classic", Fg: tcell.ColorWhite, Bg: tcell.ColorBlack, Accent: tcell.ColorDarkGray},
	"matrix":  {Name: "matrix", Fg: tcell.NewRGBColor(80, 255, 120), Bg: tcell.ColorBlack, Accent: tcell.NewRGBColor(0, 80, 0)},
	"neon":    {Name: "neon", Fg: tcell.NewRGBColor(80, 255, 255), Bg: tcell.ColorBlack, Accent: tcell.NewRGBColor(100, 0, 120)},
	"amber":   {Name: "amber", Fg: tcell.NewRGBColor(255, 176, 0), Bg: tcell.ColorBlack, Accent: tcell.NewRGBColor(80, 40, 0)},
}

func themeByName(name string, customColor string) (Theme, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "mono" {
		fg, err := parseHexColor(customColor)
		if err != nil {
			return Theme{}, fmt.Errorf("theme mono needs --color=HEX: %w", err)
		}
		return Theme{Name: "mono", Fg: fg, Bg: tcell.ColorBlack, Accent: tcell.ColorDarkGray}, nil
	}
	t, ok := themes[name]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q (have: classic, matrix, neon, amber, mono)", name)
	}
	return t, nil
}

func parseHexColor(s string) (tcell.Color, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return 0, fmt.Errorf("expected 6-digit hex like #ff8800, got %q", s)
	}
	var r, g, b uint8
	_, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b)
	if err != nil {
		return 0, fmt.Errorf("invalid hex %q: %w", s, err)
	}
	return tcell.NewRGBColor(int32(r), int32(g), int32(b)), nil
}
