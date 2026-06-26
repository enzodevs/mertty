package main

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	hStep   = 4  // columns per horizontal scroll
	maxFitX = 14 // node spacing ceiling when auto-fitting width
	maxFitY = 5  // node spacing ceiling when auto-fitting height
	maxZoom = 40 // node spacing ceiling when zooming by hand
)

// rkey identifies a cached render: a diagram at a specific spacing.
type rkey struct{ block, x, y int }

// model is the Bubble Tea state. The current diagram is re-rendered to fit the
// pane whenever the window resizes; renders are cached so resizing stays cheap.
type model struct {
	file   string
	blocks []block
	cur    int

	w, h    int  // terminal size
	px, py  int  // current node spacing
	autofit bool // re-fit spacing on resize, vs manual zoom

	xoff, yoff int // scroll offsets, used only when a diagram overflows
	help       bool

	cache map[rkey]rendered
}

func newModel(file string, blocks []block) model {
	return model{
		file:    file,
		blocks:  blocks,
		autofit: true,
		py:      1,
		cache:   map[rkey]rendered{},
	}
}

func (m model) Init() tea.Cmd { return nil }

// at returns the current diagram rendered at the given spacing, caching it.
func (m model) at(x, y int) rendered {
	k := rkey{m.cur, x, y}
	if r, ok := m.cache[k]; ok {
		return r
	}
	r := renderMermaid(m.blocks[m.cur].raw, x, y)
	m.cache[k] = r // map is shared across model copies, so this persists
	return r
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.refit()
		return m, nil

	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+c" || key == "q" {
			return m, tea.Quit
		}
		if m.help {
			if key == "?" || key == "esc" {
				m.help = false
			}
			return m, nil
		}
		switch key {
		case "?":
			m.help = true
		case "esc":
			return m, tea.Quit
		case "up", "k":
			m.yoff--
		case "down", "j":
			m.yoff++
		case "left", "h":
			m.xoff -= hStep
		case "right", "l":
			m.xoff += hStep
		case "pgup", "b":
			m.yoff -= max(1, m.viewH()-1)
		case "pgdown", "f", " ":
			m.yoff += max(1, m.viewH()-1)
		case "home", "g":
			m.xoff, m.yoff = 0, 0
		case "end", "G":
			r := m.at(m.px, m.py)
			m.yoff = r.h
		case "n", "]", "tab":
			if m.cur < len(m.blocks)-1 {
				m.cur++
				m.xoff, m.yoff = 0, 0
				m.refit()
			}
		case "p", "[", "shift+tab":
			if m.cur > 0 {
				m.cur--
				m.xoff, m.yoff = 0, 0
				m.refit()
			}
		case "+", "=":
			m.zoom(+1)
		case "-", "_":
			m.zoom(-1)
		case "0", "f0":
			m.autofit = true
			m.refit()
		}
		m.clamp()
		return m, nil
	}
	return m, nil
}

// refit chooses node spacing for the current pane (when auto-fitting) and
// resets scroll into bounds.
func (m *model) refit() {
	if m.autofit {
		m.px = m.fitAxis(true, m.w, maxFitX)
		m.py = m.fitAxis(false, m.viewH(), maxFitY)
	}
	m.clamp()
}

// fitAxis binary-searches the largest spacing whose rendered size still fits
// target. Width depends only on x, height only on y, so each axis fits alone.
func (m model) fitAxis(horizontal bool, target, ceil int) int {
	lo, hi, best := 0, ceil, 0
	for lo <= hi {
		mid := (lo + hi) / 2
		var dim int
		if horizontal {
			dim = m.at(mid, 0).w
		} else {
			dim = m.at(0, mid).h
		}
		if dim <= target {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func (m *model) zoom(delta int) {
	m.autofit = false
	m.px = clampInt(m.px+delta, 0, maxZoom)
	m.py = clampInt(m.py+delta, 0, maxZoom/2)
	m.clamp()
}

func (m model) View() string {
	if m.w == 0 || m.h == 0 {
		return "loading…"
	}
	if m.help {
		return m.helpView()
	}

	r := m.at(m.px, m.py)
	lines := strings.Split(m.content(r), "\n")
	cw, _ := dims(strings.Join(lines, "\n"))
	viewH, viewW := m.viewH(), m.w

	// Center the diagram when it fits; otherwise pin to the top-left and scroll.
	topPad, leftPad := 0, 0
	if len(lines) < viewH {
		topPad = (viewH - len(lines)) / 2
	}
	if cw < viewW {
		leftPad = (viewW - cw) / 2
	}

	var b strings.Builder
	for row := 0; row < viewH; row++ {
		var out string
		if src := m.yoff + row - topPad; src >= 0 && src < len(lines) {
			runes := []rune(lines[src])
			if leftPad > 0 {
				out = strings.Repeat(" ", leftPad) + string(runes)
			} else if m.xoff < len(runes) {
				out = string(runes[m.xoff:min(m.xoff+viewW, len(runes))])
			}
		}
		if pad := viewW - len([]rune(out)); pad > 0 {
			out += strings.Repeat(" ", pad)
		}
		b.WriteString(colorize(out))
		b.WriteByte('\n')
	}
	b.WriteString(m.statusBar(r))
	return b.String()
}

// content returns the lines to show for a render: its art, a friendly error,
// or an empty-diagram note.
func (m model) content(r rendered) string {
	switch {
	case r.err != "":
		return "  couldn't render this diagram\n\n  " +
			strings.ReplaceAll(r.err, "\n", "\n  ") +
			"\n\n  (mermaid-ascii draws flowchart, sequence and state diagrams)"
	case r.art == "":
		return "  (empty diagram)"
	default:
		return r.art
	}
}

func (m model) viewH() int {
	if h := m.h - 1; h > 0 { // reserve one row for the status bar
		return h
	}
	return 1
}

// clamp keeps scroll offsets inside the current diagram, and zeroes them when
// the diagram fits (so centering can take over).
func (m *model) clamp() {
	r := m.at(m.px, m.py)
	lines := strings.Split(m.content(r), "\n")
	cw, _ := dims(strings.Join(lines, "\n"))

	m.yoff = clampInt(m.yoff, 0, max(0, len(lines)-m.viewH()))
	m.xoff = clampInt(m.xoff, 0, max(0, cw-m.w))
}

func (m model) statusBar(r rendered) string {
	mode := "fit"
	if !m.autofit {
		mode = "zoom"
	}
	hint := ""
	if r.w > m.w {
		hint = " ◀▶"
	}
	if r.h > m.viewH() {
		hint += " ▲▼"
	}
	left := fmt.Sprintf(" %s  ·  diagram %d/%d  ·  %s %dx%d%s ",
		filepath.Base(m.file), m.cur+1, len(m.blocks), mode, m.px, m.py, hint)
	right := " +/-: zoom · n/p: next · ?: help · q: quit "

	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	var bar string
	if gap >= 0 {
		bar = left + strings.Repeat(" ", gap) + right
	} else {
		bar = left
	}
	if rs := []rune(bar); len(rs) > m.w {
		bar = string(rs[:m.w])
	}
	return lipgloss.NewStyle().Reverse(true).Render(bar)
}

func (m model) helpView() string {
	help := []string{
		"",
		"  mertty — keys",
		"",
		"   resize the window      the diagram re-fits your pane",
		"",
		"   + / -                  zoom in / out (spread or compact nodes)",
		"   0                      back to auto-fit",
		"   arrows / h j k l       scroll when a diagram overflows",
		"   PgUp PgDn  b f         page up / down",
		"   g / G                  jump to top / bottom",
		"   n / p   ] [  Tab       next / previous diagram",
		"   ?                      toggle this help",
		"   q  Esc                 quit",
		"",
		"  press any key to close",
	}
	var b strings.Builder
	for r := 0; r < m.h; r++ {
		if r < len(help) {
			b.WriteString(help[r])
		}
		if r < m.h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
