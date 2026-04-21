package main

import (
	"fmt"
	"strings"
)

// Rule encodes a life-like outer-totalistic rule. Birth[n] / Survive[n] indicate
// whether a dead / alive cell transitions to alive given n live neighbours.
type Rule struct {
	Birth, Survive [9]bool
	Text           string
}

// ParseRule parses a B/S rule string such as "B3/S23" or "B36/S23".
// The prefix letters and slash are required; digits must be in 0..8.
func ParseRule(s string) (Rule, error) {
	orig := s
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return Rule{}, fmt.Errorf("rule %q: expected format B<digits>/S<digits>", orig)
	}

	var r Rule
	r.Text = fmt.Sprintf("B%s/S%s",
		strings.TrimPrefix(strings.ToUpper(parts[0]), "B"),
		strings.TrimPrefix(strings.ToUpper(parts[1]), "S"))

	for i, part := range parts {
		part = strings.ToUpper(strings.TrimSpace(part))
		var prefix byte = 'B'
		if i == 1 {
			prefix = 'S'
		}
		if len(part) == 0 || part[0] != prefix {
			return Rule{}, fmt.Errorf("rule %q: part %q missing prefix %c", orig, part, prefix)
		}
		digits := part[1:]
		for _, d := range digits {
			if d < '0' || d > '8' {
				return Rule{}, fmt.Errorf("rule %q: invalid digit %q", orig, d)
			}
			n := int(d - '0')
			if i == 0 {
				r.Birth[n] = true
			} else {
				r.Survive[n] = true
			}
		}
	}
	return r, nil
}
