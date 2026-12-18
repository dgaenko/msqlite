package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type scrollTextView struct {
	*tview.TextView
	scroll    panelScroll
	dragging  bool
	grab      int
	skipClick bool
}

func newScrollTextView(tv *tview.TextView) *scrollTextView {
	return &scrollTextView{TextView: tv}
}

func (v *scrollTextView) Draw(screen tcell.Screen) {
	v.TextView.Draw(screen)
	bx, by, bw, bh := v.TextView.GetRect()
	_, _, _, visible := v.TextView.GetInnerRect()
	total := v.TextView.GetWrappedLineCount()
	off, _ := v.TextView.GetScrollOffset()
	var ps panelScroll
	if total > visible && visible > 0 && bh >= 5 {
		ps = makePanelScroll(panelScrollTable, by, bh, total, visible, off)
		ps.x = bx + bw - 1
	}
	v.scroll = ps
	if !ps.has {
		return
	}
	trackStyle, thumbStyle, arrowStyle := scrollStyles()
	for yy := ps.y; yy < ps.y+ps.h; yy++ {
		screen.SetContent(ps.x, yy, scrollTrackRune, nil, trackStyle)
	}
	screen.SetContent(ps.x, ps.y-1, scrollUpRune, nil, arrowStyle)
	screen.SetContent(ps.x, ps.y+ps.h, scrollDownRune, nil, arrowStyle)
	for yy := ps.thumbY; yy < ps.thumbY+ps.thumbH; yy++ {
		screen.SetContent(ps.x, yy, scrollThumbRune, nil, thumbStyle)
	}
}

func (v *scrollTextView) scrollToY(y, grab int) {
	s := &v.scroll
	if !s.has || s.h <= s.thumbH {
		return
	}
	pos := clampInt(y-s.y-grab, 0, s.h-s.thumbH)
	off := 0
	if s.maxOff > 0 {
		off = pos * s.maxOff / (s.h - s.thumbH)
	}
	v.setScrollOffset(off)
}

func (v *scrollTextView) scrollBy(delta int) {
	if !v.scroll.has {
		return
	}
	row, _ := v.TextView.GetScrollOffset()
	v.setScrollOffset(row + delta)
}

func (v *scrollTextView) setScrollOffset(row int) {
	s := &v.scroll
	row = clampInt(row, 0, s.maxOff)
	_, col := v.TextView.GetScrollOffset()
	v.TextView.ScrollTo(row, col)
	s.off = row
}

func (v *scrollTextView) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	return v.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		if v.skipClick {
			v.skipClick = false
			if action == tview.MouseLeftClick {
				return true, nil
			}
		}
		x, y := event.Position()
		s := &v.scroll
		if v.dragging {
			switch action {
			case tview.MouseMove:
				if event.Buttons()&tcell.ButtonPrimary != 0 {
					v.scrollToY(y, v.grab)
				}
				return true, v
			case tview.MouseLeftUp:
				v.dragging = false
				v.skipClick = true
				return true, nil
			default:
				return true, v
			}
		}
		if action == tview.MouseLeftDown && s.has && x == s.x {
			if y == s.y-1 {
				v.scrollBy(-1)
				v.skipClick = true
				return true, nil
			}
			if y == s.y+s.h {
				v.scrollBy(1)
				v.skipClick = true
				return true, nil
			}
			if y >= s.y && y < s.y+s.h {
				grab := s.thumbH / 2
				if y >= s.thumbY && y < s.thumbY+s.thumbH {
					grab = y - s.thumbY
				}
				v.dragging = true
				v.grab = grab
				v.scrollToY(y, grab)
				return true, v
			}
		}
		return v.TextView.MouseHandler()(action, event, setFocus)
	})
}
