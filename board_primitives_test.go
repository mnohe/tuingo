package tuingo

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestDocumentEscapesAuthoredMarkupAndResetsStyles(t *testing.T) {
	doc := Document("== Heading\nA **bold** word and `code` and _italic_.\n- [x] checked\n* [ ] open\n[red] literal\x1b\u009b\u202e")
	text := strings.Join(doc.Render(40), "\n")
	for _, want := range []string{"[::bu]Heading" + reset, "[::b]bold" + reset, "[#80cbc4]code" + reset, "[::i]italic" + reset, "☑", "☐", tview.Escape("[red] literal")} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	if strings.ContainsAny(text, "\x1b\u009b\u202e") {
		t.Fatal("terminal controls escaped filtering")
	}
	// Unmatched markup is literal, and wide graphemes and combining marks survive.
	if got := Inline("**unfinished 中 e\u0301 [blue]"); got != tview.Escape("**unfinished 中 e\u0301 [blue]") {
		t.Fatal(got)
	}
}

func TestFinderTypingSelectionRefreshAndEmptyResults(t *testing.T) {
	items := []FindItem{{"a", "A [red]", "中 e\u0301"}, {"b", "B", "second"}}
	opened, closed := "", false
	f := NewFinder(func(q string) []FindItem {
		if q == "none" {
			return nil
		}
		return items
	}, func(k string) { opened = k }, func() { closed = true })
	rows := listed(t, f, 30, 8)
	if !strings.Contains(strings.Join(rows, "\n"), "A [red]") {
		t.Fatal(rows)
	}
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, 0), nil)
	if f.Selected() != "b" {
		t.Fatal("arrow lost query focus or selection")
	}
	items = []FindItem{items[1], items[0]}
	f.Refresh()
	if f.Selected() != "b" {
		t.Fatal("refresh lost stable key")
	}
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil)
	if opened != "b" {
		t.Fatal(opened)
	}
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'q', 0), nil)
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'r', 0), nil)
	if f.GetText() != "qr" || closed {
		t.Fatal("typing treated as board commands")
	}
	f.SetText("none")
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, 0), nil)
	opened = ""
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil)
	if f.Selected() != "" || opened != "" {
		t.Fatal("empty list opened a stale match")
	}
	f.field.InputHandler()(tcell.NewEventKey(tcell.KeyEsc, 0, 0), nil)
	if !closed {
		t.Fatal("escape did not close")
	}
	for _, size := range [][2]int{{1, 1}, {2, 3}, {12, 6}, {64, 15}} {
		listed(t, f, size[0], size[1])
	}
}

func TestSelectionPreservesLiteralLabelsAndUsesEnter(t *testing.T) {
	got := ""
	s := NewSelection(func(k string) { got = k }, func() { got = "cancel" })
	s.Show("Projects", []Option{{"one", "[red] first"}, {"two", "中 second"}}, "two")
	if s.Selected() != "two" {
		t.Fatal("highlight lost")
	}
	s.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil)
	if got != "two" {
		t.Fatal(got)
	}
	s.InputHandler()(tcell.NewEventKey(tcell.KeyHome, 0, 0), nil)
	if !strings.Contains(strings.Join(listed(t, s, 30, 6), "\n"), "[red] first") {
		t.Fatal("label interpreted as style")
	}
	s.InputHandler()(tcell.NewEventKey(tcell.KeyEsc, 0, 0), nil)
	if got != "cancel" {
		t.Fatal(got)
	}
}

func TestCardGridReflowRetainsSelectionAndReconcilesRemoval(t *testing.T) {
	items := []CardItem{{ID: "a", Card: Card{Label: "A"}}, {ID: "b", Card: Card{Label: "B"}}, {ID: "c", Card: Card{Label: "C"}}}
	p := NewCardPane("Grid").SetRenderFunc(func(p *CardPane, w int) { p.DrawGrid(items, 10, max(1, w/11)) })
	listed(t, p, 26, 10)
	p.Select("b")
	if !p.Move(-1, 0) || p.Selected() != "a" {
		t.Fatal("grid parent navigation")
	}
	p.Select("c")
	listed(t, p, 12, 8)
	if p.Selected() != "c" || p.Rects()[2].Y != 8 {
		t.Fatal("resize lost identity or layout")
	}
	items = items[:2]
	p.Render()
	if p.Selected() != "a" || len(p.Rects()) != 2 {
		t.Fatal("stale selection survived removal")
	}
	listed(t, p, 1, 1)
}

func TestBoardScreenComposesAndClipsItsBody(t *testing.T) {
	body := tview.NewBox()
	b := NewBoardScreen(body)
	b.Tabs.Set([]string{"Lanes", "Graph"}, 0)
	b.Footer.Set("q", "quit")
	b.Status.SetText("status")
	rows := listed(t, b, 40, 12)
	x, y, w, h := body.GetRect()
	if x != 0 || y != 1 || w != 40 || h != 9 {
		t.Fatalf("body %d,%d %dx%d", x, y, w, h)
	}
	if !strings.Contains(rows[10], "status") || !strings.Contains(rows[11], "quit") {
		t.Fatal(rows)
	}
	for _, size := range [][2]int{{1, 1}, {2, 2}, {3, 3}, {40, 12}} {
		listed(t, b, size[0], size[1])
	}
	b.Tabs, b.Footer, b.Status = nil, nil, nil
	listed(t, b, 40, 12)
	_, y, _, h = body.GetRect()
	if y != 0 || h != 12 {
		t.Fatal("omitted chrome reserved space")
	}
}

func TestTextBoxUpdatesBlocksWithoutResettingScrollOrActions(t *testing.T) {
	opened := false
	v := NewTextBox(func(rune) { opened = true }, func() {})
	v.ShowBlocks("Details", []Block{Document(strings.Repeat("long content\n", 60))}, []Key{{Rune: 'o', Label: "Open"}}, "")
	drawn(t, v, 60)
	v.InputHandler()(tcell.NewEventKey(tcell.KeyPgDn, 0, 0), nil)
	before, _ := v.GetScrollOffset()
	v.SetBlocks([]Block{Document(strings.Repeat("new content\n", 60))})
	drawn(t, v, 40)
	after, _ := v.GetScrollOffset()
	if before == 0 || after != before || !strings.Contains(v.GetText(true), "new content") {
		t.Fatal("refresh lost scroll or content")
	}
	v.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'o', 0), nil)
	if !opened {
		t.Fatal("refresh removed action")
	}
}

func TestPromptCanClearAFilterWithoutChangingDefaultSubmission(t *testing.T) {
	called := false
	p := Prompt("Filter", func(s string, ok bool) { called = ok && s == "" })
	p.field.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil)
	if called {
		t.Fatal("default accepts empty input")
	}
	p.SetAllowEmpty(true).SetText("x").SetAcceptanceFunc(func(s string, _ rune) bool { return s == Clean(s) })
	p.field.InputHandler()(tcell.NewEventKey(tcell.KeyCtrlU, 0, 0), nil)
	p.field.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, 0), nil)
	if !called {
		t.Fatal("empty filter was not submitted")
	}
}

func TestTextBoxCanReplacePlainTextWithEmptyBlocks(t *testing.T) {
	v := NewTextBox(func(rune) {}, func() {})
	v.Show("Plain", []string{"Old content"}, nil, "")
	drawn(t, v, 40)
	v.SetBlocks(nil)
	drawn(t, v, 40)
	if got := v.GetText(true); got != "" {
		t.Fatalf("empty update retained %q", got)
	}
}
