package main

import (
	"strings"
	"testing"
)

func TestExtractMultipleBlocks(t *testing.T) {
	src := "intro\n```mermaid\nflowchart LR\n  A-->B\n```\nmid\n" +
		"```mermaid\nstateDiagram-v2\n  [*] --> X: go\n```\nrest\n"

	blocks := extractBlocks(src)
	if len(blocks) != 2 {
		t.Fatalf("want 2 blocks, got %d", len(blocks))
	}
}

func TestStateDiagramConverted(t *testing.T) {
	src := "```mermaid\nstateDiagram-v2\n  [*] --> X: go\n```"
	b := extractBlocks(src)[0]

	if !strings.Contains(b.raw, "graph TD") {
		t.Errorf("header not converted to graph TD:\n%s", b.raw)
	}
	if strings.Contains(b.raw, "[*]") {
		t.Errorf("[*] marker not replaced:\n%s", b.raw)
	}
	if !strings.Contains(b.raw, "-->|go| X") {
		t.Errorf("edge label not converted:\n%s", b.raw)
	}
}

func TestSequenceGroupingStripped(t *testing.T) {
	src := "```mermaid\nsequenceDiagram\n  A->>B: hi\n  alt ok\n  B-->>A: yes\n  end\n```"
	b := extractBlocks(src)[0]

	for _, bad := range []string{"alt ok", "\nend", "  end"} {
		if strings.Contains(b.raw, bad) {
			t.Errorf("grouping keyword %q not stripped:\n%s", bad, b.raw)
		}
	}
	if !strings.Contains(b.raw, "A->>B: hi") {
		t.Errorf("message line lost:\n%s", b.raw)
	}
}

func TestRawMermaidNoFences(t *testing.T) {
	blocks := extractBlocks("flowchart LR\n  A-->B\n")
	if len(blocks) != 1 {
		t.Fatalf("want 1 block for raw mermaid, got %d", len(blocks))
	}
}

func TestDirectivesStripped(t *testing.T) {
	src := "```mermaid\n---\ntitle: x\n---\nflowchart LR\n  A-->B\n  classDef foo fill:#eee\n```"
	b := extractBlocks(src)[0]
	for _, bad := range []string{"title:", "classDef", "---"} {
		if strings.Contains(b.raw, bad) {
			t.Errorf("directive %q not stripped:\n%s", bad, b.raw)
		}
	}
}
