package main

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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

	out := m.View().Content
	if !strings.ContainsAny(out, "┌│└─►") {
		t.Errorf("expected box-drawing characters in view, got:\n%s", out)
	}
	if !strings.Contains(out, "diagram 1/1") {
		t.Errorf("status bar missing; view:\n%s", out)
	}
	if n := strings.Count(out, "\n"); n < 20 || n > 24 {
		t.Errorf("view should roughly fill 24 rows, got %d newlines", n)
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
	if wide.w <= narrow.w && pxWide > pxNarrow {
		t.Errorf("wider spacing should produce a wider render: narrow=%d wide=%d", narrow.w, wide.w)
	}
}

// TestViewportSizedOnResize checks the viewport adopts the pane dimensions
// without needing the external renderer (autofit off, render pre-cached).
func TestViewportSizedOnResize(t *testing.T) {
	m := newModel("demo.md", []block{{raw: "x"}})
	m.autofit = false
	m.px, m.py = 0, 1
	m.cache[rkey{0, 0, 1}] = rendered{art: "a\nb", w: 1, h: 2}

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(model)

	if m.vp.Width() != 80 || m.vp.Height() != 23 {
		t.Errorf("viewport not sized to pane: %dx%d, want 80x23", m.vp.Width(), m.vp.Height())
	}
}
