package tuingo

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Selection is a literal keyed list. Enter chooses an item; Escape cancels.
// Unlike Choice, selecting an item commits immediately rather than on Space.
type Selection struct {
	*tview.List
	options []Option
	title   string
}

// NewSelection returns an empty selection dialog.
func NewSelection(pick func(string), close func()) *Selection {
	s := &Selection{List: newDialogList()}
	s.SetSelectedFunc(func(i int, _ string, _ string, _ rune) {
		if i >= 0 && i < len(s.options) && pick != nil {
			pick(s.options[i].Key)
		}
	})
	s.SetInputCapture(func(e *tcell.EventKey) *tcell.EventKey {
		if e.Key() == tcell.KeyEsc {
			if close != nil {
				close()
			}
			return nil
		}
		return e
	})
	return s
}

// Show replaces the options and highlights the supplied key.
func (s *Selection) Show(title string, options []Option, current string) {
	s.title, s.options = title, append([]Option(nil), options...)
	s.SetTitle(" " + Literal(title) + " ")
	s.Clear()
	for i, o := range s.options {
		s.AddItem(Literal(o.Label), "", 0, nil)
		if o.Key == current {
			s.SetCurrentItem(i)
		}
	}
}

// Selected returns the highlighted key, empty when the list is empty.
func (s *Selection) Selected() string {
	if i := s.GetCurrentItem(); i >= 0 && i < len(s.options) {
		return s.options[i].Key
	}
	return ""
}

// Size fits the list and its title to the screen.
func (s *Selection) Size(sw, sh int) (int, int) {
	labels := make([]string, len(s.options))
	for i, o := range s.options {
		labels[i] = Clean(o.Label)
	}
	return dialogSize(s.title, labels, sw, sh)
}
