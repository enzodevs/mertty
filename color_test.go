package main

import (
	"regexp"
	"strings"
	"testing"
)

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestColorizePreservesWidth(t *testing.T) {
	useColor = true
	defer func() { useColor = true }()

	line := "┌──┐ A ──► B"
	got := colorize(line)

	if got == line {
		t.Fatal("expected color escapes to be added")
	}
	// Stripping the escapes must return exactly the original text, which is what
	// keeps the viewport's width math correct.
	if stripped := ansiRE.ReplaceAllString(got, ""); stripped != line {
		t.Errorf("color changed the text: %q -> %q", line, stripped)
	}
}

func TestColorizeDisabled(t *testing.T) {
	useColor = false
	defer func() { useColor = true }()

	line := "┌──┐ A ──► B"
	if got := colorize(line); got != line {
		t.Errorf("expected untouched text when color is off, got %q", got)
	}
}

func TestColorizeLeavesPlainText(t *testing.T) {
	useColor = true
	defer func() { useColor = true }()

	if got := colorize("just words"); strings.Contains(got, "\x1b[") {
		t.Errorf("plain text should not be colored, got %q", got)
	}
}
