package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type parenToggle struct {
	*tview.Box
	side     rune
	active   int
	onToggle func(int)
}

func newParenToggle(side rune, active int, onToggle func(int)) *parenToggle {
	return &parenToggle{
		Box:      tview.NewBox(),
		side:     side,
		active:   active,
		onToggle: onToggle,
	}
}

func (p *parenToggle) Toggle() {
	p.active = (p.active + 1) % 3
	if p.onToggle != nil {
		p.onToggle(p.active)
	}
}

func (p *parenToggle) Draw(screen tcell.Screen) {
	p.Box.DrawForSubclass(screen, p)
	x, y, w, h := p.GetRect()
	if w <= 0 || h <= 0 {
		return
	}
	style := tcell.StyleDefault.Foreground(colDialogTitle).Background(colFieldBg)
	if p.active == 0 {
		style = style.Foreground(colDim)
	}
	if p.HasFocus() {
		style = tcell.StyleDefault.Foreground(colSelFg).Background(colSelBg).Bold(true)
	}
	for i := 0; i < w; i++ {
		screen.SetContent(x+i, y, ' ', nil, style)
	}
	n := p.active
	if n <= 0 {
		n = 1
	}
	if n > w {
		n = w
	}
	for i := 0; i < n; i++ {
		screen.SetContent(x+i, y, p.side, nil, style)
	}
}

func (p *parenToggle) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) (bool, tview.Primitive) {
	return p.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) (bool, tview.Primitive) {
		if !p.InRect(event.Position()) {
			return false, nil
		}
		switch action {
		case tview.MouseLeftDown:
			setFocus(p)
			p.Toggle()
			return true, nil
		case tview.MouseLeftClick:
			return true, nil
		}
		return false, nil
	})
}
