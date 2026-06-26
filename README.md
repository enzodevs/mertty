<p align="center">
  <img src="assets/banner.png" alt="mertty" width="520">
</p>

<h1 align="center">mertty</h1>

<p align="center">
  <strong>Mermaid diagrams in your terminal, sized to your pane.</strong>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/go-1.23%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.23+">
  <img src="https://img.shields.io/badge/render-pure%20text-blue.svg" alt="Pure text">
</p>

---

Mermaid diagrams live inside markdown, but reading one usually means leaving the
terminal. You open a browser, export a PNG, or squint at raw syntax. mertty
draws the diagram where you already are, as plain terminal text, and re-fits it
every time you resize the pane.

It started as a one-line shell helper that printed a diagram and stopped there.
mertty adds the part static output cannot give you: a live view that grows and
shrinks with the window.

## What it does

- **Renders as Unicode box-art.** No browser, no Chromium, no image files. Just
  characters your terminal already draws.
- **Colors the structure.** Edges and arrowheads get a soft accent; label text
  keeps your terminal foreground, so contrast stays right on any background. Set
  `NO_COLOR` or pass `--no-color` to turn it off.
- **Re-fits on resize.** Drag the window wider and the diagram spreads; make it
  narrow and the diagram compacts. The fit runs on every resize.
- **Pages through a whole file.** One keypress moves to the next diagram, so a
  spec with five diagrams is five `n` presses, not five files.
- **Reads real mermaid.** Flowcharts, sequence diagrams, and state diagrams
  (state diagrams are rewritten to graph form). Styling lines like `classDef`,
  `%%{init}`, and `title:` are stripped for you.
- **Fails soft.** A diagram it cannot draw shows a short message in place,
  rather than taking down the view.

## Install

mertty renders through [`mermaid-ascii`](https://github.com/AlexanderGrooff/mermaid-ascii),
so install both:

```bash
go install github.com/AlexanderGrooff/mermaid-ascii@latest
go install github.com/enzodevs/mertty@latest
```

From source:

```bash
git clone https://github.com/enzodevs/mertty
cd mertty
make build      # produces ./mertty
```

## Usage

```bash
mertty docs/architecture.md     # open the interactive viewer
mertty diagram.mmd              # a single raw mermaid file
mertty -w 100 spec.md           # print every diagram fitted to 100 cols, then exit
```

The `-w` form writes plain text to stdout, so it pipes (`mertty -w 120 spec.md | less -R`)
and runs fine where there is no terminal.

| Key | Action |
| --- | --- |
| resize the window | the diagram re-fits the pane |
| `+` / `-` | zoom in or out by hand |
| `0` | return to auto-fit |
| `arrows` / `h j k l` | scroll a diagram that overflows |
| mouse wheel | scroll vertically |
| `g` / `G` | jump to top or bottom |
| `n` / `p` (`]` `[` `Tab`) | next or previous diagram |
| `?` | help |
| `q` / `Esc` | quit |

## How it works

```
markdown  ->  extract ```mermaid blocks  ->  clean and normalize
          ->  mermaid-ascii at fitted node spacing  ->  Bubble Tea viewport
```

On each resize, mertty binary-searches the node spacing whose rendered width
best fills the current pane, then centers the result. Width and height fit
independently, and every render is cached, so resizing stays cheap.

One honest limit: terminal text cannot reflow a graph the way an SVG can. A node
box never shrinks below its own label, so a wide diagram (a sequence diagram with
six participants, for example) reaches that floor and scrolls instead of
shrinking further. Diagrams with room to breathe resize live.

## Credits

Rendering by [`mermaid-ascii`](https://github.com/AlexanderGrooff/mermaid-ascii)
from Alexander Grooff. The TUI is built on Charm's v2 line:
[Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Bubbles](https://github.com/charmbracelet/bubbles) (viewport), and
[Lip Gloss](https://github.com/charmbracelet/lipgloss).

## License

MIT. See [LICENSE](LICENSE).
