package tuingo

import "testing"

func TestViewStateRestoresRebuiltPanesByKey(t *testing.T) {
	left, right := pane(), pane()
	left.Select("c")
	left.ScrollTo(7, 9)
	right.Select("d")
	right.ScrollTo(2, 5)
	saved := CaptureViewState(map[string]*CardPane{"left": left, "right": right}, "right")
	// Changes to the old primitives cannot change the captured state.
	left.Select("a")
	left.ScrollTo(0, 0)
	left, right = pane(), pane()
	left.SetTitle("renamed")
	focus := saved.Restore(map[string]*CardPane{"right": right, "left": left})
	if focus != "right" || left.State() != (PaneState{"c", 7, 9}) || right.State() != (PaneState{"d", 2, 5}) {
		t.Fatalf("restore: focus %q, left %+v, right %+v", focus, left.State(), right.State())
	}
}

func TestViewStateKeepsCurrentSelectionWhenSavedCardDisappears(t *testing.T) {
	p := pane()
	p.Select("c")
	saved := CaptureViewState(map[string]*CardPane{"main": p}, "main")
	p = pane()
	p.Clear()
	p.Place("new", 0, 0, 10, 3, "")
	p.Select("new")
	called := false
	p.SetChangedFunc(func() { called = true }).SetSelectedFunc(func(string) { called = true })
	saved.Restore(map[string]*CardPane{"main": p})
	if p.Selected() != "new" || called {
		t.Fatalf("missing saved card: selected %q, callback %v", p.Selected(), called)
	}
}

func TestViewStateIgnoresRemovedPanesAndLeavesNewPanesAlone(t *testing.T) {
	saved := CaptureViewState(map[string]*CardPane{"removed": pane(), "nil": nil}, "removed")
	newPane := pane()
	newPane.Select("b")
	newPane.ScrollTo(3, 4)
	before := newPane.State()
	if focus := saved.Restore(map[string]*CardPane{"new": newPane, "removed": nil}); focus != "" {
		t.Fatalf("removed focus restored: %q", focus)
	}
	if newPane.State() != before {
		t.Fatal("new pane was changed")
	}
}

func TestPaneStateRestoresWithoutRevealingOrCallingBack(t *testing.T) {
	p := pane()
	called := false
	p.SetChangedFunc(func() { called = true }).SetSelectedFunc(func(string) { called = true })
	p.RestoreState(PaneState{Selected: "d", X: -1, Y: -2})
	if got := p.State(); got != (PaneState{"d", 0, 0}) || called {
		t.Fatalf("restore: %+v, callback %v", got, called)
	}
}

func TestViewStateZeroAndUnknownFocus(t *testing.T) {
	p := pane()
	before := p.State()
	var zero ViewState
	if focus := zero.Restore(map[string]*CardPane{"main": p}); focus != "" || p.State() != before {
		t.Fatalf("zero state changed view: %q, %+v", focus, p.State())
	}
	saved := CaptureViewState(map[string]*CardPane{"main": p}, "missing")
	if saved.Focus != "" || saved.Restore(nil) != "" {
		t.Fatal("unknown focus was retained")
	}
}
