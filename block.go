package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// block is one mermaid diagram extracted from a source file, kept as cleaned
// source. Pixel-art is produced on demand by renderMermaid at a chosen spacing.
type block struct {
	raw string
}

// rendered is a single mermaid-ascii output at a specific spacing, with its
// measured dimensions so the viewport can fit and center it.
type rendered struct {
	art  string
	err  string
	w, h int
}

var (
	reFence    = regexp.MustCompile("^```mermaid")
	reType     = regexp.MustCompile(`(flowchart|graph|sequenceDiagram|stateDiagram(-v2)?)`)
	reStrip    = regexp.MustCompile(`^\s*(%%|---|title:|classDef|class |style |linkStyle|note |direction )`)
	reSeqGroup = regexp.MustCompile(`^\s*(alt|else|opt|loop|par|and|end|rect|activate|deactivate|autonumber)(\s|$)`)
	reStateHdr = regexp.MustCompile(`^\s*stateDiagram(-v2)?.*`)
	reStarMark = regexp.MustCompile(`\[\*\]`)
	reStateLbl = regexp.MustCompile(`-->\s*([A-Za-z0-9_]+)\s*:\s*(.+)$`)
)

// extractBlocks pulls every ```mermaid fenced block out of a markdown source.
// A file with no fences is treated as a single raw mermaid document.
func extractBlocks(src string) []block {
	if !strings.Contains(src, "```mermaid") {
		body := strings.TrimSpace(src)
		if body == "" {
			return nil
		}
		return []block{{raw: clean(body)}}
	}

	var blocks []block
	var buf []string
	in := false
	for _, ln := range strings.Split(src, "\n") {
		switch {
		case !in && reFence.MatchString(ln):
			in, buf = true, nil
		case in && strings.HasPrefix(strings.TrimSpace(ln), "```"):
			blocks = append(blocks, block{raw: clean(strings.Join(buf, "\n"))})
			in = false
		case in:
			buf = append(buf, ln)
		}
	}
	return blocks
}

// clean normalizes a mermaid block into something mermaid-ascii can parse:
// it drops styling and directive noise, rewrites state diagrams as graphs, and
// strips sequence-diagram grouping constructs.
func clean(body string) string {
	typ := reType.FindString(body)

	var kept []string
	for _, ln := range strings.Split(body, "\n") {
		if reStrip.MatchString(ln) {
			continue
		}
		kept = append(kept, ln)
	}

	switch {
	case strings.HasPrefix(typ, "stateDiagram"):
		for i, ln := range kept {
			ln = reStateHdr.ReplaceAllString(ln, "graph TD")
			ln = reStarMark.ReplaceAllString(ln, "START")
			ln = reStateLbl.ReplaceAllString(ln, "-->|$2| $1")
			kept[i] = ln
		}
	case typ == "sequenceDiagram":
		filtered := kept[:0]
		for _, ln := range kept {
			if reSeqGroup.MatchString(ln) {
				continue
			}
			filtered = append(filtered, ln)
		}
		kept = filtered
	}

	return strings.TrimRight(strings.Join(kept, "\n"), "\n")
}

// mermaidBin locates the mermaid-ascii renderer, preferring $PATH and falling
// back to the default `go install` location.
func mermaidBin() string {
	if p, err := exec.LookPath("mermaid-ascii"); err == nil {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "go", "bin", "mermaid-ascii")
	}
	return "mermaid-ascii"
}

// renderMermaid shells out once at the given node spacing and reports the art
// plus its measured size. Larger px/py spread nodes further apart.
func renderMermaid(raw string, px, py int) rendered {
	cmd := exec.Command(mermaidBin(), "-f", "-", "-x", strconv.Itoa(px), "-y", strconv.Itoa(py))
	cmd.Stdin = strings.NewReader(raw)
	var out, errBuf strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errBuf.String())
		if msg == "" {
			msg = err.Error()
		}
		return rendered{err: msg}
	}
	art := strings.TrimRight(out.String(), "\n")
	w, h := dims(art)
	return rendered{art: art, w: w, h: h}
}

// dims reports the widest line (in runes) and the line count of s.
func dims(s string) (w, h int) {
	if s == "" {
		return 0, 0
	}
	lines := strings.Split(s, "\n")
	for _, ln := range lines {
		if n := len([]rune(ln)); n > w {
			w = n
		}
	}
	return w, len(lines)
}

// fitPadX picks the largest horizontal spacing (up to capX) whose rendered
// width still fits target, falling back to the most compact render otherwise.
// Used by the non-interactive --width mode.
func fitPadX(raw string, target, capX int) (int, rendered) {
	lo, hi, best := 0, capX, 0
	var bestR rendered
	for lo <= hi {
		mid := (lo + hi) / 2
		r := renderMermaid(raw, mid, 1)
		if r.err != "" {
			return 0, r
		}
		if r.w <= target {
			best, bestR = mid, r
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if bestR.art == "" {
		bestR = renderMermaid(raw, 0, 1)
	}
	return best, bestR
}
