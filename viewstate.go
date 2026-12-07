package tuingo

// PaneState is the selected card and viewport offset of a CardPane.
// It contains no card content and can be retained when a pane is rebuilt.
type PaneState struct {
	Selected string
	X, Y     int
}

// State captures the selection and scroll position. Call it on the UI loop.
func (p *CardPane) State() PaneState {
	x, y := p.Offset()
	return PaneState{Selected: p.Selected(), X: x, Y: y}
}

// RestoreState restores a viewport and selects the saved card if it is still
// placed. Otherwise the current selection is kept. Place or render the new
// content before calling RestoreState. It does not render, reveal the selection
// or invoke callbacks. Negative offsets are clamped to zero by ScrollTo.
// Call it on the UI loop.
func (p *CardPane) RestoreState(state PaneState) {
	for _, rect := range p.rects {
		if rect.ID == state.Selected {
			p.Select(state.Selected)
			break
		}
	}
	p.ScrollTo(state.X, state.Y)
}

// ViewState retains the presentation state of a collection of card panes.
// Applications supply stable, nonempty pane keys, independent of titles, ordering and
// primitive instances. Keep a separate ViewState for each switchable view.
type ViewState struct {
	Focus string
	Panes map[string]PaneState
}

// CaptureViewState snapshots panes and the focused pane key. Nil panes are
// ignored, as are empty keys. An unknown focus key is recorded as empty. The snapshot does not
// retain panes or share mutable state with them. Call it on the UI loop.
func CaptureViewState(panes map[string]*CardPane, focus string) ViewState {
	state := ViewState{Panes: make(map[string]PaneState, len(panes))}
	for key, pane := range panes {
		if key != "" && pane != nil {
			state.Panes[key] = pane.State()
		}
	}
	if focus != "" && panes[focus] != nil {
		state.Focus = focus
	}
	return state
}

// Restore restores the saved state of panes that still exist and returns the
// saved focus key if its pane still exists, or empty otherwise. New panes are
// left unchanged. Nil panes are ignored. The caller chooses a fallback focus
// and gives focus to the returned pane through its application or container.
// Render the new panes before restoring; call Restore on the UI loop.
func (state ViewState) Restore(panes map[string]*CardPane) string {
	for key, saved := range state.Panes {
		if pane := panes[key]; key != "" && pane != nil {
			pane.RestoreState(saved)
		}
	}
	if state.Focus != "" && panes[state.Focus] != nil {
		return state.Focus
	}
	return ""
}
