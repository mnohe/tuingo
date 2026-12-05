package tuingo

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// BoardScreen arranges tabs, a flexible body, one status row and a key footer.
// The body owns its content and input. Omitted chrome takes no space.
type BoardScreen struct {
	*tview.Box
	Tabs   *Tabs
	Footer *Footer
	Status *tview.TextView
	body   tview.Primitive
}

// NewBoardScreen creates a board frame with terminal-default colors.
func NewBoardScreen(body tview.Primitive) *BoardScreen {
	return &BoardScreen{Box: tview.NewBox(), Tabs: NewTabs(), Footer: NewFooter(), Status: tview.NewTextView().SetDynamicColors(true).SetWrap(false), body: body}
}

// SetBody changes the body without replacing the chrome.
func (b *BoardScreen) SetBody(body tview.Primitive) *BoardScreen { b.body = body; return b }

// Draw fits the chrome and body to the available rectangle, including tiny screens.
func (b *BoardScreen) Draw(screen tcell.Screen) {
	b.DrawForSubclass(screen, b)
	x, y, w, h := b.GetInnerRect()
	if w <= 0 || h <= 0 {
		return
	}
	top, bottom := y, y+h
	if b.Tabs != nil {
		b.Tabs.SetRect(x, top, w, 1)
		b.Tabs.Draw(screen)
		top++
	}
	if b.Footer != nil && bottom > top {
		bottom--
		b.Footer.SetRect(x, bottom, w, 1)
		b.Footer.Draw(screen)
	}
	if b.Status != nil && bottom > top {
		bottom--
		b.Status.SetRect(x, bottom, w, 1)
		b.Status.Draw(screen)
	}
	if b.body != nil {
		b.body.SetRect(x, top, w, max(0, bottom-top))
		if bottom > top {
			b.body.Draw(screen)
		}
	}
}

// Focus delegates to the body.
func (b *BoardScreen) Focus(delegate func(tview.Primitive)) {
	if b.body != nil {
		delegate(b.body)
	} else {
		b.Box.Focus(delegate)
	}
}

// HasFocus reports whether the body or frame is focused.
func (b *BoardScreen) HasFocus() bool {
	return b.Box.HasFocus() || (b.body != nil && b.body.HasFocus())
}

// InputHandler forwards events to the body.
func (b *BoardScreen) InputHandler() func(*tcell.EventKey, func(tview.Primitive)) {
	return b.WrapInputHandler(func(e *tcell.EventKey, focus func(tview.Primitive)) {
		if b.body != nil {
			if h := b.body.InputHandler(); h != nil {
				h(e, focus)
			}
		}
	})
}

// MouseHandler forwards mouse events to the body.
func (b *BoardScreen) MouseHandler() func(tview.MouseAction, *tcell.EventMouse, func(tview.Primitive)) (bool, tview.Primitive) {
	return b.WrapMouseHandler(func(a tview.MouseAction, e *tcell.EventMouse, f func(tview.Primitive)) (bool, tview.Primitive) {
		if b.body != nil {
			if h := b.body.MouseHandler(); h != nil {
				return h(a, e, f)
			}
		}
		return false, nil
	})
}

// Part is a primitive with a proportional share of a Split's space.
type Part struct {
	Item   tview.Primitive
	Weight int
}

// Split arranges parts horizontally, or vertically when rows is true. It is a
// convenience composition over tview.Flex; each part receives at least weight 1.
func Split(rows bool, parts ...Part) *tview.Flex {
	f := tview.NewFlex()
	if rows {
		f.SetDirection(tview.FlexRow)
	}
	for i, p := range parts {
		f.AddItem(p.Item, 0, max(1, p.Weight), i == 0)
	}
	return f
}
