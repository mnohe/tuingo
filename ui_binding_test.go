package tuingo

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestChecklistUpdateTracksKeyAndFallsBackAfterRemoval(t *testing.T) {
	c := NewChecklist(func(string) {}, func() {})
	c.Show("Filters", []Row{{Key: "a"}, {Key: "b"}}, nil)
	c.SetCurrentItem(1)
	c.Update([]Row{{Key: "b"}, {Key: "a"}, {Key: "c"}}, map[string]bool{"b": true})
	if c.Selected() != "b" || c.GetCurrentItem() != 0 {
		t.Fatal("highlight followed the old index")
	}
	c.Update([]Row{{Key: "c"}}, nil)
	if c.Selected() != "c" {
		t.Fatal("removed row did not fall back")
	}
	c.Update(nil, nil)
	if c.Selected() != "" {
		t.Fatal("empty list retained a key")
	}
}

func TestSelectionShortcutsChooseCurrentOptionsAndPreserveEscape(t *testing.T) {
	var picked string
	closed := false
	s := NewSelection(func(key string) { picked = key }, func() { closed = true })
	s.Show("Chats", []Option{{Key: "a", Label: "first"}, {Key: "b", Label: "second"}}, "b")
	s.SetShortcuts("123456789")
	if s.Selected() != "b" {
		t.Fatal("shortcuts changed selection")
	}
	handle := func(e *tcell.EventKey) { s.InputHandler()(e, func(tview.Primitive) {}) }
	handle(r('2'))
	if picked != "b" {
		t.Fatalf("shortcut selected %q", picked)
	}
	picked = ""
	s.Show("Changed", []Option{{Key: "c", Label: "new"}}, "c")
	handle(r('2'))
	if picked != "" {
		t.Fatal("obsolete shortcut remained")
	}
	handle(r('1'))
	if picked != "c" {
		t.Fatal("shortcut did not follow replacement options")
	}
	s.SetShortcuts("")
	picked = ""
	handle(r('1'))
	if picked != "" {
		t.Fatal("shortcuts were not disabled")
	}
	handle(esc())
	if !closed {
		t.Fatal("Escape stopped cancelling")
	}
}

func TestHostOpenDialogSizesStylesAndRestoresFocus(t *testing.T) {
	app := tview.NewApplication()
	root := tview.NewBox()
	h := NewHost(app, root).SetDialogColors(tcell.ColorRed, tcell.ColorBlue)
	app.SetRoot(h, true).SetFocus(root)
	selection := NewSelection(func(string) {}, func() {})
	selection.Show("Choose", []Option{{Key: "a", Label: "A"}}, "a")
	h.OpenDialog("choose", selection, nil, "")
	if _, ok := h.GetPage("choose").(*Centered); !ok {
		t.Fatal("sized dialog was not centered")
	}
	if selection.GetBorderColor() != tcell.ColorRed {
		t.Fatal("dialog colors were not applied")
	}
	footer := NewFooter()
	h.OpenDialog("choose", selection, footer, "f")
	if _, ok := h.GetPage("choose").(*Anchored); !ok {
		t.Fatal("dialog was not anchored")
	}
	h.Close("choose")
	if app.GetFocus() != root || h.Modal() {
		t.Fatal("replacement lost original focus custody")
	}
	unsized := tview.NewBox()
	h.OpenDialog("plain", unsized, nil, "")
	if h.GetPage("plain") != unsized {
		t.Fatal("unsized primitive was wrapped")
	}
}

func TestLaneFocusTraversalTracksVisibleOrder(t *testing.T) {
	row := NewLaneRow(10, "pinned")
	if row.FocusNext("missing", 1) != "" {
		t.Fatal("empty row acquired focus")
	}
	row.SetLanes(Lane{Key: "pinned", Item: tview.NewBox(), Width: 12}, Lane{Key: "a", Item: tview.NewBox(), Width: 12}, Lane{Key: "b", Item: tview.NewBox(), Width: 12})
	if row.FocusNext("b", 1) != "pinned" || row.FocusNext("pinned", -1) != "b" {
		t.Fatal("focus did not wrap")
	}
	row.Move("b", -1)
	if row.FocusNext("pinned", 1) != "b" {
		t.Fatal("focus ignored reordered lanes")
	}
	row.SetLanes(Lane{Key: "pinned", Item: tview.NewBox(), Width: 12}, Lane{Key: "a", Item: tview.NewBox(), Width: 12})
	if row.FocusNext("b", 1) != "pinned" {
		t.Fatal("removed lane did not fall back")
	}
}
