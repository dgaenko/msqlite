package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type arrowDropDown struct {
	*tview.DropDown
	labelWidth int
}

func newArrowDropDown(label string, labelWidth int) *arrowDropDown {
	return &arrowDropDown{
		DropDown:   tview.NewDropDown().SetLabel(label).SetLabelWidth(labelWidth),
		labelWidth: labelWidth,
	}
}

func (d *arrowDropDown) Draw(screen tcell.Screen) {
	x, y, width, height := d.GetInnerRect()
	lw := d.labelWidth
	if lw <= 0 {
		lw = tview.TaggedStringWidth(d.GetLabel())
	}
	fw := width - lw
	if fw < 0 {
		fw = 0
	}
	d.DropDown.SetFieldWidth(fw)
	d.DropDown.Draw(screen)
	if fw <= 0 || height <= 0 {
		return
	}
	ax := x + lw + fw - 1
	sw, sh := screen.Size()
	if ax < 0 || ax >= sw || y < 0 || y >= sh {
		return
	}
	_, _, style, _ := screen.GetContent(ax, y)
	screen.SetContent(ax, y, '▾', nil, style)
}
