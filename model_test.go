package main

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func haveRenderer() bool {
	_, err := os.Stat(mermaidBin())
	return err == nil
}

// TestViewRendersThroughTUI drives the model the way Bubble Tea would: it sends
// a window size, then renders, and checks real box-art comes out the far end.
func TestViewRendersThroughTUI(t *testing.T) {
	if !haveRenderer() {
		t.Skip("mermaid-ascii not installed; skipping render integration test")
	}

	blocks := extractBlocks("```mermaid\nflowchart LR\n  A[Runtime] --> B[Registry]\n  B --> C[Tools]\n```")
	m := newModel("demo.md", blocks)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(model)

	out := m.View()
	if !strings.ContainsAny(out, "┌│└─►") {
		t.Errorf("expected box-drawing characters in view, got:\n%s", out)
	}
	if !strings.Contains(out, "diagram 1/1") {
		t.Errorf("status bar missing; view:\n%s", out)
	}
	if got, want := strings.Count(out, "\n"), 24-1; got != want {
		t.Errorf("view should fill the screen: want %d newlines, got %d", want, got)
	}
}

// TestDiagramRefitsToWidth is the heart of the responsiveness claim: a wider
// pane should choose equal-or-greater node spacing, and the render must never
// exceed the pane it was fitted to.
func TestDiagramRefitsToWidth(t *testing.T) {
	if !haveRenderer() {
		t.Skip("mermaid-ascii not installed")
	}

	raw := extractBlocks("```mermaid\nflowchart LR\n  A[Runtime] --> B[Extension Registry]\n  B --> C[tools.Registry]\n  B --> D[commands.Dispatch]\n```")[0].raw

	pxNarrow, narrow := fitPadX(raw, 70, maxFitX)
	pxWide, wide := fitPadX(raw, 130, maxFitX)

	if narrow.err != "" || wide.err != "" {
		t.Fatalf("render error: %q / %q", narrow.err, wide.err)
	}
	if pxWide < pxNarrow {
		t.Errorf("wider pane should not use tighter spacing: narrow px=%d wide px=%d", pxNarrow, pxWide)
	}
	if narrow.w > 70 && pxNarrow > 0 {
		t.Errorf("fitted render overflowed its target width: got %d > 70", narrow.w)
	}
	if wide.w <= narrow.w && pxWide > pxNarrow {
		t.Errorf("wider spacing should produce a wider render: narrow=%d wide=%d", narrow.w, wide.w)
	}
}

func TestScrollClampsToBounds(t *testing.T) {
	m := newModel("demo.md", []block{{raw: "x"}})
	m.cache[rkey{0, 0, 0}] = rendered{art: "l1\nl2\nl3", w: 2, h: 3}
	m.w, m.h = 20, 10
	m.px, m.py = 0, 0

	m.yoff, m.xoff = 999, 999
	m.clamp()
	if m.yoff != 0 || m.xoff != 0 {
		t.Errorf("offsets not clamped for a diagram that fits: yoff=%d xoff=%d", m.yoff, m.xoff)
	}
}
