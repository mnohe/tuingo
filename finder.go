package tuingo

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// FindItem is a keyed match with a bold label and optional plain description.
// Keys must be unique; labels and descriptions are literal text.
type FindItem struct{ Key, Label, Text string }

// Finder keeps typing in a field while arrows select live search results.
// The owner supplies matches and decides what opening one does. Call Refresh
// on the UI loop when the underlying dataset changes.
type Finder struct {
	*tview.Flex
	field       *tview.InputField
	list        *tview.List
	items       []FindItem
	search      func(string) []FindItem
	width, rows int
}

// NewFinder builds a live finder. Enter opens the selected key, Escape calls
// close, and every other printable key (including q and r) edits the query.
func NewFinder(search func(string) []FindItem, open func(string), close func()) *Finder {
	f := &Finder{Flex: tview.NewFlex().SetDirection(tview.FlexRow),
		field: tview.NewInputField().SetLabel("› "), list: tview.NewList().ShowSecondaryText(false),
		search: search, width: 64, rows: 12}
	f.SetBorder(true).SetTitle(" Find ").SetTitleAlign(tview.AlignLeft)
	f.field.SetFieldBackgroundColor(tview.Styles.PrimitiveBackgroundColor)
	f.field.SetAcceptanceFunc(func(text string, _ rune) bool { return text == Clean(text) })
	f.field.SetChangedFunc(func(string) { f.Refresh() })
	f.field.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		switch e.Key() {
		case tcell.KeyDown:
			f.list.SetCurrentItem(min(f.list.GetCurrentItem()+1, max(0, len(f.items)-1)))
		case tcell.KeyUp:
			f.list.SetCurrentItem(max(0, f.list.GetCurrentItem()-1))
		case tcell.KeyEnter:
			if key := f.Selected(); key != "" && open != nil {
				open(key)
			}
		case tcell.KeyEsc:
			if close != nil {
				close()
			}
		default:
			return e
		}
		return nil
	})
	f.AddItem(f.field, 1, 0, true).AddItem(f.list, 0, 1, false)
	f.Refresh()
	return f
}

// SetText sets the query and refreshes the matches.
func (f *Finder) SetText(text string) *Finder {
	f.field.SetText(Clean(text))
	return f
}

// GetText returns the current query.
func (f *Finder) GetText() string { return f.field.GetText() }

// Selected returns the selected key, or empty when no matches exist.
func (f *Finder) Selected() string {
	if i := f.list.GetCurrentItem(); i >= 0 && i < len(f.items) {
		return f.items[i].Key
	}
	return ""
}

// SetSize sets the preferred width and maximum number of result rows.
func (f *Finder) SetSize(width, rows int) *Finder {
	f.width, f.rows = max(1, width), max(1, rows)
	return f
}

// Size fits the preferred dimensions to the screen, for Center or Anchor.
func (f *Finder) Size(sw, sh int) (int, int) {
	return min(f.width, max(0, sw)), min(f.rows+3, max(0, sh))
}

// Refresh looks up matches again, retaining the selected key if it survives.
func (f *Finder) Refresh() {
	selected := f.Selected()
	f.items = nil
	if f.search != nil {
		f.items = append([]FindItem(nil), f.search(f.field.GetText())...)
	}
	f.list.Clear()
	for i := range f.items {
		f.list.AddItem("", "", 0, nil)
		if f.items[i].Key == selected {
			f.list.SetCurrentItem(i)
		}
	}
	if len(f.items) == 0 {
		f.list.AddItem("[::d]No matching items"+reset, "", 0, nil)
	}
	f.label()
}

func (f *Finder) label() {
	_, _, w, _ := f.GetInnerRect()
	for i, item := range f.items {
		label := Truncate(Clean(item.Label), max(0, w))
		text := "[::b]" + Literal(label) + reset
		if item.Text != "" {
			text += " " + Literal(Shorten(Clean(item.Text), max(0, w-Width(label)-1)))
		}
		f.list.SetItemText(i, text, "")
	}
}

// Draw refits match labels to the current width and draws the field and list.
func (f *Finder) Draw(screen tcell.Screen) {
	f.label()
	f.Flex.Draw(screen)
}

// Focus keeps typing in the query field, independently of the result highlight.
func (f *Finder) Focus(delegate func(tview.Primitive)) { delegate(f.field) }
