package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	panelScrollList byte = iota + 1
	panelScrollTable
)

type panelScroll struct {
	has     bool
	kind    byte
	x       int
	y       int
	h       int
	thumbY  int
	thumbH  int
	maxOff  int
	visible int
	off     int
}

func panelScrollState(p tview.Primitive) panelScroll {
	switch v := p.(type) {
	case *tview.List:
		total := v.GetItemCount()
		_, _, _, visible := v.GetInnerRect()
		if total == 0 || visible <= 0 || total <= visible {
			return panelScroll{}
		}
		off, _ := v.GetOffset()
		_, by, _, bh := v.GetRect()
		return makePanelScroll(panelScrollList, by, bh, total, visible, off)
	case *tview.Table:
		total := v.GetRowCount() - 1
		_, _, _, innerH := v.GetInnerRect()
		visible := innerH - 1
		if total <= 0 || visible <= 0 || total <= visible {
			return panelScroll{}
		}
		rowOff, _ := v.GetOffset()
		_, by, _, bh := v.GetRect()
		return makePanelScroll(panelScrollTable, by, bh, total, visible, rowOff)
	}
	return panelScroll{}
}

func makePanelScroll(kind byte, by, bh, total, visible, off int) panelScroll {
	trackH := bh - 4
	if trackH <= 0 {
		return panelScroll{}
	}
	ps := panelScroll{
		has:     true,
		kind:    kind,
		y:       by + 2,
		h:       trackH,
		maxOff:  total - visible,
		visible: visible,
	}
	off = clampInt(off, 0, ps.maxOff)
	ps.off = off
	thumbH := trackH * visible / total
	thumbH = clampInt(thumbH, 1, trackH)
	ps.thumbH = thumbH
	pos := 0
	if ps.maxOff > 0 && trackH > thumbH {
		pos = (trackH - thumbH) * off / ps.maxOff
	}
	ps.thumbY = ps.y + pos
	return ps
}

func (s *splitView) drawPanelScrollbars(screen tcell.Screen) {
	prims := [2]tview.Primitive{s.left, s.right}
	trackStyle, thumbStyle, arrowStyle := scrollStyles()
	for i, p := range prims {
		ps := panelScrollState(p)
		if ps.has {
			bx, _, bw, _ := p.GetRect()
			ps.x = bx + bw - 1
		}
		s.scroll[i] = ps
		if !ps.has {
			continue
		}
		for yy := ps.y; yy < ps.y+ps.h; yy++ {
			screen.SetContent(ps.x, yy, scrollTrackRune, nil, trackStyle)
		}
		screen.SetContent(ps.x, ps.y-1, scrollUpRune, nil, arrowStyle)
		screen.SetContent(ps.x, ps.y+ps.h, scrollDownRune, nil, arrowStyle)
		for yy := ps.thumbY; yy < ps.thumbY+ps.thumbH; yy++ {
			screen.SetContent(ps.x, yy, scrollThumbRune, nil, thumbStyle)
		}
	}
}

func (s *splitView) startPanelScroll(x, y int) (bool, tview.Primitive) {
	for i := range s.scroll {
		ps := &s.scroll[i]
		if !ps.has || x != ps.x {
			continue
		}
		if y == ps.y-1 {
			s.applyPanelScroll(i, ps.off-1)
			s.skipClick = true
			return true, nil
		}
		if y == ps.y+ps.h {
			s.applyPanelScroll(i, ps.off+1)
			s.skipClick = true
			return true, nil
		}
		if y < ps.y || y >= ps.y+ps.h {
			continue
		}
		grab := ps.thumbH / 2
		if y >= ps.thumbY && y < ps.thumbY+ps.thumbH {
			grab = y - ps.thumbY
		}
		s.scrollDrag = byte(i + 1)
		s.scrollGrab = grab
		s.scrollPanelTo(i, y, grab)
		return true, s
	}
	return false, nil
}

func (s *splitView) scrollPanelTo(index, y, grab int) {
	if index < 0 || index >= len(s.scroll) {
		return
	}
	ps := &s.scroll[index]
	if !ps.has || ps.h <= ps.thumbH {
		return
	}
	pos := y - ps.y - grab
	pos = clampInt(pos, 0, ps.h-ps.thumbH)
	off := 0
	if ps.maxOff > 0 {
		off = pos * ps.maxOff / (ps.h - ps.thumbH)
	}
	s.applyPanelScroll(index, off)
}

func (s *splitView) applyPanelScroll(index, off int) {
	if index < 0 || index >= len(s.scroll) {
		return
	}
	ps := &s.scroll[index]
	if !ps.has {
		return
	}
	off = clampInt(off, 0, ps.maxOff)
	ps.off = off
	prim := s.left
	if index == 1 {
		prim = s.right
	}
	switch ps.kind {
	case panelScrollList:
		list, ok := prim.(*tview.List)
		if !ok {
			return
		}
		_, hOff := list.GetOffset()
		list.SetOffset(off, hOff)
		cur := list.GetCurrentItem()
		newCur := clampInt(cur, off, off+ps.visible-1)
		if newCur != cur {
			list.SetCurrentItem(newCur)
		}
	case panelScrollTable:
		table, ok := prim.(*tview.Table)
		if !ok {
			return
		}
		_, colOff := table.GetOffset()
		table.SetOffset(off, colOff)
		row, col := table.GetSelection()
		start := 1 + off
		end := start + ps.visible - 1
		if end >= table.GetRowCount() {
			end = table.GetRowCount() - 1
		}
		newRow := clampInt(row, start, end)
		if newRow != row {
			table.Select(newRow, col)
		}
	}
}
