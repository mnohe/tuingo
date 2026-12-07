package tuingo

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// SizedPrimitive is a primitive that chooses its size from the available screen.
// Tuingo's list dialogs, TextBox and LinePrompt implement it.
type SizedPrimitive interface {
	tview.Primitive
	Size(screenWidth, screenHeight int) (width, height int)
}

type dialogColors struct{ border, title tcell.Color }

// SetDialogColors sets the border and title colors applied by subsequent calls
// to OpenDialog. Open continues to use the primitive's own presentation.
func (h *Host) SetDialogColors(border, title tcell.Color) *Host {
	h.dialogColors = &dialogColors{border, title}
	return h
}

// OpenDialog opens a modal dialog using its Size method when available. With a
// footer it is anchored above key; otherwise it is centered. Unsized primitives
// retain their own placement. Colors configured with SetDialogColors are applied
// to primitives exposing tview's box setters. Call on the UI loop.
func (h *Host) OpenDialog(name string, p tview.Primitive, footer *Footer, key string) {
	if colors := h.dialogColors; colors != nil {
		if box, ok := p.(interface {
			SetBorderColor(tcell.Color) *tview.Box
			SetTitleColor(tcell.Color) *tview.Box
		}); ok {
			box.SetBorderColor(colors.border).SetTitleColor(colors.title)
		}
	}
	if sized, ok := p.(SizedPrimitive); ok {
		if footer != nil {
			p = Anchor(sized, footer, key, sized.Size)
		} else {
			p = Center(sized, sized.Size)
		}
	}
	h.Open(name, p)
}
