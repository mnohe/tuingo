package tuingo

import "github.com/gdamore/tcell/v2"

// CardItem is a keyed card for grid layout. Keys must be unique within a pane.
type CardItem struct {
	ID   string
	Card Card
}

// DrawGrid places cards in row-major order with one column between cards and one
// row between card rows. Horizontal navigation follows adjacent cards in a row.
// Widths below four are clamped to four; the viewport clips oversized cards.
func (p *CardPane) DrawGrid(items []CardItem, width, columns int) {
	width, columns = max(4, width), max(1, columns)
	for i, item := range items {
		parent := ""
		if i%columns > 0 {
			parent = items[i-1].ID
		}
		p.DrawCard(item.ID, (i%columns)*(width+1), (i/columns)*4, width, item.Card, parent)
	}
}

// TreeGroup is a sequence of roots optionally introduced by a plain-text label.
type TreeGroup struct {
	Label string
	Roots []*Node
}

// DrawForest stacks trees and optional group headings, leaving one row between
// trees. card supplies presentation for each node; the owner supplies topology.
func (p *CardPane) DrawForest(groups []TreeGroup, width int, card func(string) Card, edge tcell.Style) {
	y := 0
	for _, group := range groups {
		if group.Label != "" {
			p.Put(0, y, Clean(group.Label), tcell.StyleDefault.Bold(true))
			y++
		}
		for _, root := range group.Roots {
			y += p.DrawTree(root, 0, y, max(4, width), card, edge) + 1
		}
	}
}
