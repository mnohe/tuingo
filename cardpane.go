// Package tuingo holds terminal primitives on tview and tcell for screens built from cards,
// panes and notices: a card pane, a debounced file watcher, a self-clearing notice, tabs, a
// key legend, a centered overlay, and column-counted text helpers.
package tuingo

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
)

// Rect is a placed rectangle with an id and the id of the rectangle it hangs off.
type Rect struct {
	ID     string
	X, Y   int
	W, H   int
	Parent string
}

type cell struct {
	r     rune
	comb  []rune
	style tcell.Style
	width int // -1 marks the trailing column of a wide grapheme
}

// CardPane is a bordered, titled viewport over a plane of cells larger than itself, with
// rectangles placed on the plane that a cursor moves between. The plane is drawn with Put,
// the rectangles declared with Place, and the pane scrolls so the selection stays visible.
type CardPane struct {
	*tview.Box
	rows     [][]cell
	rects    []Rect
	selected string
	ox, oy   int
	idle     tcell.Color
	focused  tcell.Color
	onSelect func(id string)
	onChange func()
	render   func(pane *CardPane, width int)
	empty    string
}

// NewCardPane returns an empty pane with the given title in its border.
func NewCardPane(title string) *CardPane {
	p := &CardPane{Box: tview.NewBox(), idle: tcell.ColorGray, focused: tcell.ColorBlue}
	p.SetBorder(true).SetTitle(" " + title + " ").SetTitleAlign(tview.AlignLeft)
	return p
}

// SetFocusColors sets the border and title color when idle and when focused.
func (p *CardPane) SetFocusColors(idle, focused tcell.Color) *CardPane {
	p.idle, p.focused = idle, focused
	return p
}

// SetSelectedFunc sets the function called with the selected id on enter.
func (p *CardPane) SetSelectedFunc(fn func(id string)) *CardPane {
	p.onSelect = fn
	return p
}

// SetChangedFunc sets the function called after the cursor moves, for the owner to redraw
// the plane with the new selection.
func (p *CardPane) SetChangedFunc(fn func()) *CardPane {
	p.onChange = fn
	return p
}

// SetRenderFunc supplies the plane's contents at its inner width. It runs on
// every draw and when Render is called, on the UI loop. The callback adds cells
// and rectangles; Render clears old content and retains selection and scrolling.
// Leave it nil to manage the plane directly with Clear, Put and Place.
func (p *CardPane) SetRenderFunc(fn func(pane *CardPane, width int)) *CardPane {
	p.render = fn
	return p
}

// SetEmptyText sets a plain dim message for a callback-rendered plane without
// rectangles. Empty text disables the message. The default is no message.
func (p *CardPane) SetEmptyText(text string) *CardPane { p.empty = Clean(text); return p }

// Render rebuilds callback-supplied content immediately. Use it after replacing
// a dataset so input cannot act on a disappeared rectangle before the next draw.
func (p *CardPane) Render() {
	if p.render == nil {
		return
	}
	selected := p.Selected()
	_, _, width, _ := p.GetInnerRect()
	p.Clear()
	p.render(p, max(4, width))
	if len(p.rects) == 0 && p.empty != "" {
		p.Put(1, 0, p.empty, tcell.StyleDefault.Dim(true))
	}
	p.Select(selected)
	p.Reveal()
}

// Clear empties the plane and the rectangles; the selection and scroll position stay, so a
// redraw of the same content keeps the cursor where it was.
func (p *CardPane) Clear() {
	p.rows, p.rects = nil, nil
}

// Put writes plain text on the plane at (x, y) in terminal columns. Grapheme clusters
// stay intact, including wide characters and combining marks. Text outside the top or
// left edge is clipped; a wide character crossing the left edge is omitted.
func (p *CardPane) Put(x, y int, text string, style tcell.Style) {
	if y < 0 {
		return
	}
	for len(p.rows) <= y {
		p.rows = append(p.rows, nil)
	}
	row := p.rows[y]
	blank := cell{r: ' ', style: tcell.StyleDefault, width: 1}
	clear := func(at int) {
		if row[at].width == -1 && at > 0 {
			row[at-1] = blank
		}
		if row[at].width == 2 && at+1 < len(row) {
			row[at+1] = blank
		}
		row[at] = blank
	}
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		w := g.Width()
		if w == 0 {
			continue
		}
		if x < 0 {
			x += w
			continue
		}
		for len(row) < x+w {
			row = append(row, blank)
		}
		for i := 0; i < w; i++ {
			clear(x + i)
		}
		runes := g.Runes()
		row[x] = cell{r: runes[0], comb: runes[1:], style: style, width: w}
		if w == 2 {
			row[x+1] = cell{r: ' ', style: style, width: -1}
		}
		x += w
	}
	p.rows[y] = row
}

// At returns the first rune of the grapheme at (x, y), a space where nothing was put
// or in the trailing column of a wide grapheme.
func (p *CardPane) At(x, y int) rune {
	if y >= 0 && x >= 0 && y < len(p.rows) && x < len(p.rows[y]) {
		return p.rows[y][x].r
	}
	return ' '
}

// Place declares a rectangle the cursor can land on. parent is the id of the rectangle an
// arrow leads back to, or empty.
func (p *CardPane) Place(id string, x, y, w, h int, parent string) {
	p.rects = append(p.rects, Rect{id, x, y, w, h, parent})
}

// Rects returns the rectangles placed since the last Clear, in placement order.
func (p *CardPane) Rects() []Rect { return p.rects }

// Select moves the selection to id, or to the first rectangle when id is not placed.
func (p *CardPane) Select(id string) {
	for _, r := range p.rects {
		if r.ID == id {
			p.selected = id
			return
		}
	}
	p.selected = ""
	if len(p.rects) > 0 {
		p.selected = p.rects[0].ID
	}
}

// Selected returns the selected id, empty when nothing is placed.
func (p *CardPane) Selected() string { return p.selected }

func (p *CardPane) current() *Rect {
	for i := range p.rects {
		if p.rects[i].ID == p.selected {
			return &p.rects[i]
		}
	}
	return nil
}

// Move moves the selection: left to the parent, right to the first rectangle hanging off
// the selection, up and down to the nearest rectangle in that direction, preferring the same
// column. It reports whether the selection changed.
func (p *CardPane) Move(dx, dy int) bool {
	cur := p.current()
	if cur == nil {
		return false
	}
	best := ""
	switch {
	case dx < 0:
		best = cur.Parent
	case dx > 0:
		for _, r := range p.rects {
			if r.Parent == p.selected {
				best = r.ID
				break
			}
		}
	default:
		bestScore := -1.0
		for _, r := range p.rects {
			if (r.Y-cur.Y)*dy <= 0 {
				continue
			}
			score := float64(abs(r.Y-cur.Y)) + 0.5*float64(abs(r.X-cur.X))
			if bestScore < 0 || score < bestScore {
				best, bestScore = r.ID, score
			}
		}
	}
	if best == "" {
		return false
	}
	p.selected = best
	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Reveal scrolls the least that brings the selected rectangle inside the viewport.
func (p *CardPane) Reveal() {
	_, _, w, h := p.GetInnerRect()
	if r := p.current(); r != nil {
		if r.Y < p.oy {
			p.oy = r.Y
		}
		if r.Y+r.H > p.oy+h {
			p.oy = r.Y + r.H - h
		}
		if r.X < p.ox {
			p.ox = r.X
		}
		if r.X+r.W > p.ox+w {
			p.ox = r.X + r.W - w
		}
	}
	if p.oy < 0 {
		p.oy = 0
	}
	if p.ox < 0 {
		p.ox = 0
	}
}

// ScrollTo sets the plane coordinate shown at the viewport's top-left corner.
func (p *CardPane) ScrollTo(x, y int) { p.ox, p.oy = max(0, x), max(0, y) }

// Offset returns the plane coordinate shown at the viewport's top-left corner.
func (p *CardPane) Offset() (x, y int) { return p.ox, p.oy }

// Draw draws the border, then the window of the plane the viewport shows.
func (p *CardPane) Draw(screen tcell.Screen) {
	p.Render()
	color := p.idle
	if p.HasFocus() {
		color = p.focused
	}
	p.SetBorderColor(color).SetTitleColor(color)
	p.DrawForSubclass(screen, p)
	x0, y0, w, h := p.GetInnerRect()
	for y := 0; y < h; y++ {
		py := y + p.oy
		if py >= len(p.rows) {
			break
		}
		row := p.rows[py]
		for x := 0; x < w; x++ {
			px := x + p.ox
			if px >= len(row) {
				break
			}
			c := row[px]
			if c.width == -1 {
				if x == 0 {
					screen.SetContent(x0+x, y0+y, ' ', nil, c.style)
				}
				continue
			}
			if c.width > w-x {
				screen.SetContent(x0+x, y0+y, ' ', nil, c.style)
				continue
			}
			screen.SetContent(x0+x, y0+y, c.r, c.comb, c.style)
		}
	}
}

// InputHandler moves the cursor on the arrow and vi keys and reports enter.
func (p *CardPane) InputHandler() func(event *tcell.EventKey, setFocus func(tview.Primitive)) {
	return p.WrapInputHandler(func(event *tcell.EventKey, setFocus func(tview.Primitive)) {
		dx, dy := 0, 0
		switch {
		case event.Key() == tcell.KeyUp || event.Rune() == 'k':
			dy = -1
		case event.Key() == tcell.KeyDown || event.Rune() == 'j':
			dy = 1
		case event.Key() == tcell.KeyLeft || event.Rune() == 'h':
			dx = -1
		case event.Key() == tcell.KeyRight || event.Rune() == 'l':
			dx = 1
		case event.Key() == tcell.KeyEnter:
			if p.onSelect != nil && p.selected != "" {
				p.onSelect(p.selected)
			}
			return
		default:
			return
		}
		if p.Move(dx, dy) {
			if p.onChange != nil {
				p.onChange()
			}
			p.Reveal()
		}
	})
}
