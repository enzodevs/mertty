// Command mertty renders the mermaid diagrams found in a markdown (or .mmd)
// file as native terminal box-art. The interactive view re-fits each diagram
// to your pane as you resize it; --width prints a fitted render to stdout.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

const usage = `mertty — browse mermaid diagrams in your terminal, sized to your pane.

Usage:
  mertty FILE.md            open the interactive viewer
  mertty -w COLS FILE.md    print every diagram fitted to COLS, then exit

Interactive keys:
  resize window   diagram re-fits the pane     +/-   zoom
  arrows / hjkl   scroll an overflowing diagram n/p   next / previous
  g / G           top / bottom                 ?     help
  q               quit

Color is on by default. Set NO_COLOR or pass --no-color to turn it off.
Rendering is pure terminal text (no images) via mermaid-ascii.`

// version is overridable at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	width := 0
	noColor := false
	forceColor := false
	file := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help", "help":
			fmt.Println(usage)
			return
		case "-v", "--version", "version":
			fmt.Println("mertty " + version)
			return
		case "--no-color":
			noColor = true
		case "--color":
			forceColor = true
		case "-w", "--width":
			i++
			if i >= len(args) {
				fmt.Fprintln(os.Stderr, "mertty: -w needs a column count")
				os.Exit(1)
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				fmt.Fprintf(os.Stderr, "mertty: invalid width %q\n", args[i])
				os.Exit(1)
			}
			width = n
		default:
			file = args[i]
		}
	}

	if file == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mertty: %v\n", err)
		os.Exit(1)
	}
	blocks := extractBlocks(string(data))
	if len(blocks) == 0 {
		fmt.Fprintf(os.Stderr, "mertty: no mermaid diagrams found in %s\n", file)
		os.Exit(1)
	}

	if width > 0 {
		initColor(false, noColor, forceColor)
		printFitted(file, blocks, width)
		return
	}

	initColor(true, noColor, forceColor)
	p := tea.NewProgram(newModel(file, blocks), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mertty: %v\n", err)
		os.Exit(1)
	}
}

// printFitted renders every diagram to stdout at the given width. Handy for
// piping (mertty -w 100 file | less -R) and for non-interactive environments.
func printFitted(file string, blocks []block, width int) {
	name := filepath.Base(file)
	for i, b := range blocks {
		header := fmt.Sprintf("── %s · diagram %d/%d ──", name, i+1, len(blocks))
		if useColor {
			header = "\x1b[2m" + header + "\x1b[0m"
		}
		fmt.Println(header)
		_, r := fitPadX(b.raw, width, maxFitX)
		if r.err != "" {
			fmt.Printf("  (could not render: %s)\n\n", r.err)
			continue
		}
		fmt.Println(colorize(r.art))
		fmt.Println()
	}
}
