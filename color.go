package main

import (
	"os"
	"strings"
)

// useColor gates all ANSI output. It is set once at startup by initColor.
var useColor = true

// Diagram glyphs fall into three classes. Box-drawing lines and node borders
// get a soft accent, arrowheads a brighter one, and everything else (labels,
// node text) is left at the terminal's own foreground so contrast stays right
// on any background.
const (
	clText = iota
	clEdge
	clArrow
)

const (
	ansiReset = "\x1b[0m"
	ansiEdge  = "\x1b[38;2;94;167;214m"  // #5ea7d6, soft blue
	ansiArrow = "\x1b[38;2;130;205;255m" // #82cdff, brighter cyan-blue
)

func classOf(r rune) int {
	switch r {
	case '►', '◄', '▲', '▼', '◀', '▶':
		return clArrow
	}
	if r >= 0x2500 && r <= 0x257F { // Unicode box-drawing block
		return clEdge
	}
	return clText
}

func ansiFor(c int) string {
	switch c {
	case clEdge:
		return ansiEdge
	case clArrow:
		return ansiArrow
	default:
		return ""
	}
}

// colorize wraps runs of box-art glyphs in ANSI color. It only inserts
// zero-width escapes, so the visible width of every line is unchanged, which
// keeps the viewport's cropping and centering math intact.
func colorize(s string) string {
	if !useColor {
		return s
	}
	var b strings.Builder
	cur, open := clText, false
	for _, r := range s {
		if c := classOf(r); c != cur {
			if open {
				b.WriteString(ansiReset)
				open = false
			}
			if esc := ansiFor(c); esc != "" {
				b.WriteString(esc)
				open = true
			}
			cur = c
		}
		b.WriteRune(r)
	}
	if open {
		b.WriteString(ansiReset)
	}
	return b.String()
}

// initColor decides whether to emit color. NO_COLOR and --no-color always win.
// --color forces it on. Otherwise the interactive viewer is colored, and
// --width output is colored only when stdout is a real terminal, so piping to a
// file stays clean.
func initColor(interactive, forceOff, forceOn bool) {
	switch {
	case forceOff || os.Getenv("NO_COLOR") != "":
		useColor = false
	case forceOn || interactive:
		useColor = true
	default:
		fi, err := os.Stdout.Stat()
		useColor = err == nil && fi.Mode()&os.ModeCharDevice != 0
	}
}
