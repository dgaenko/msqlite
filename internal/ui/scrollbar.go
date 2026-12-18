package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	scrollTrackRune = '░'
	scrollThumbRune = '▒'
	scrollUpRune    = '▲'
	scrollDownRune  = '▼'
	scrollLeftRune  = '◀'
	scrollRightRune = '▶'
)

func scrollStyles() (track, thumb, arrow tcell.Style) {
	track = tcell.StyleDefault.Foreground(colBorder).Background(colPanelBg)
	thumb = tcell.StyleDefault.Foreground(colFocus).Background(colPanelBg).Bold(true)
	return track, thumb, thumb
}

type tableScroll struct {
	hasV         bool
	vTrackX      int
	vTrackY      int
	vTrackH      int
	vThumbY      int
	vThumbH      int
	vMaxOff      int
	vVisibleRows int

	hasH         bool
	hTrackX      int
	hTrackY      int
	hTrackW      int
	hThumbX      int
	hThumbW      int
	hMaxOffX     int
	hScrollViewW int
	hScrollCols  int
	hWidths      []int
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (t *columnLineTable) computeColumnWidths() []int {
	totalCols := t.Table.GetColumnCount()
	widths := make([]int, totalCols)
	if totalCols == 0 {
		return widths
	}
	rowCount := t.Table.GetRowCount()
	_, _, _, innerH := t.Table.GetInnerRect()
	rowOff, _ := t.Table.GetOffset()
	rows := make([]int, 0, innerH)
	for r := 0; r < t.fixedRows && r < rowCount && len(rows) < innerH; r++ {
		rows = append(rows, r)
	}
	for r := t.fixedRows + rowOff; r < rowCount && len(rows) < innerH; r++ {
		rows = append(rows, r)
	}
	for col := 0; col < totalCols; col++ {
		maxw := 0
		for _, r := range rows {
			cell := t.Table.GetCell(r, col)
			if cell == nil {
				continue
			}
			w := tview.TaggedStringWidth(cell.Text)
			if cell.MaxWidth > 0 && cell.MaxWidth < w {
				w = cell.MaxWidth
			}
			if w > maxw {
				maxw = w
			}
		}
		widths[col] = maxw
	}
	return widths
}

func (t *columnLineTable) drawScrollbars(screen tcell.Screen) {
	t.scroll = tableScroll{}
	if !t.scrollbars {
		return
	}
	bx, by, bw, bh := t.Table.GetRect()
	if bw < 3 || bh < 3 {
		return
	}
	_, _, innerW, innerH := t.Table.GetInnerRect()
	if innerW <= 0 || innerH <= 0 {
		return
	}
	rowOff, colOff := t.Table.GetOffset()
	trackStyle, thumbStyle, arrowStyle := scrollStyles()

	totalRows := t.Table.GetRowCount()
	dataRows := totalRows - t.fixedRows
	visibleRows := innerH - t.fixedRows
	if visibleRows < 1 {
		visibleRows = 1
	}
	if dataRows > visibleRows {
		trackH := bh - 4
		if trackH > 0 {
			t.scroll.hasV = true
			t.scroll.vTrackX = bx + bw - 1
			t.scroll.vTrackY = by + 2
			t.scroll.vTrackH = trackH
			t.scroll.vMaxOff = dataRows - visibleRows
			t.scroll.vVisibleRows = visibleRows
			off := clampInt(rowOff, 0, t.scroll.vMaxOff)
			thumbH := trackH * visibleRows / dataRows
			thumbH = clampInt(thumbH, 1, trackH)
			t.scroll.vThumbH = thumbH
			pos := 0
			if t.scroll.vMaxOff > 0 && trackH > thumbH {
				pos = (trackH - thumbH) * off / t.scroll.vMaxOff
			}
			t.scroll.vThumbY = t.scroll.vTrackY + pos
			for yy := t.scroll.vTrackY; yy < t.scroll.vTrackY+trackH; yy++ {
				screen.SetContent(t.scroll.vTrackX, yy, scrollTrackRune, nil, trackStyle)
			}
			screen.SetContent(t.scroll.vTrackX, t.scroll.vTrackY-1, scrollUpRune, nil, arrowStyle)
			screen.SetContent(t.scroll.vTrackX, t.scroll.vTrackY+trackH, scrollDownRune, nil, arrowStyle)
			for yy := t.scroll.vThumbY; yy < t.scroll.vThumbY+thumbH; yy++ {
				screen.SetContent(t.scroll.vTrackX, yy, scrollThumbRune, nil, thumbStyle)
			}
		}
	}

	widths := t.computeColumnWidths()
	totalCols := len(widths)
	if totalCols > t.fixedCols {
		fixedWidth := 0
		for i := 0; i < t.fixedCols; i++ {
			fixedWidth += widths[i] + 1
		}
		scrollViewW := innerW - fixedWidth
		scrollCols := totalCols - t.fixedCols
		scrollContentW := scrollCols - 1
		for i := t.fixedCols; i < totalCols; i++ {
			scrollContentW += widths[i]
		}
		if scrollViewW > 0 && scrollContentW > scrollViewW {
			trackW := bw - 4
			if trackW > 0 {
				t.scroll.hasH = true
				t.scroll.hTrackX = bx + 2
				t.scroll.hTrackY = by + bh - 1
				t.scroll.hTrackW = trackW
				t.scroll.hScrollViewW = scrollViewW
				t.scroll.hScrollCols = scrollCols
				t.scroll.hWidths = append(t.scroll.hWidths[:0], widths...)
				t.scroll.hMaxOffX = scrollContentW - scrollViewW
				off := clampInt(colOff, 0, scrollCols-1)
				offsetX := t.scroll.offsetXFor(off, t.fixedCols)
				thumbW := trackW * scrollViewW / scrollContentW
				thumbW = clampInt(thumbW, 1, trackW)
				t.scroll.hThumbW = thumbW
				pos := 0
				if t.scroll.hMaxOffX > 0 && trackW > thumbW {
					pos = (trackW - thumbW) * offsetX / t.scroll.hMaxOffX
				}
				t.scroll.hThumbX = t.scroll.hTrackX + pos
				for xx := t.scroll.hTrackX; xx < t.scroll.hTrackX+trackW; xx++ {
					screen.SetContent(xx, t.scroll.hTrackY, scrollTrackRune, nil, trackStyle)
				}
				screen.SetContent(t.scroll.hTrackX-1, t.scroll.hTrackY, scrollLeftRune, nil, arrowStyle)
				screen.SetContent(t.scroll.hTrackX+trackW, t.scroll.hTrackY, scrollRightRune, nil, arrowStyle)
				for xx := t.scroll.hThumbX; xx < t.scroll.hThumbX+thumbW; xx++ {
					screen.SetContent(xx, t.scroll.hTrackY, scrollThumbRune, nil, thumbStyle)
				}
			}
		}
	}
}

func (s *tableScroll) offsetXFor(colOff, fixedCols int) int {
	if colOff <= 0 || len(s.hWidths) == 0 {
		return 0
	}
	maxOff := s.hScrollCols - 1
	if maxOff < 0 {
		maxOff = 0
	}
	colOff = clampInt(colOff, 0, maxOff)
	sum := 0
	for i := 0; i < colOff; i++ {
		idx := fixedCols + i
		if idx >= len(s.hWidths) {
			break
		}
		sum += s.hWidths[idx] + 1
	}
	if s.hMaxOffX > 0 && sum > s.hMaxOffX {
		sum = s.hMaxOffX
	}
	return sum
}

func (t *columnLineTable) startScrollbarDrag(x, y int) (bool, tview.Primitive) {
	s := &t.scroll
	if s.hasV && x == s.vTrackX {
		if y == s.vTrackY-1 {
			t.scrollVerticalBy(-1)
			return true, nil
		}
		if y == s.vTrackY+s.vTrackH {
			t.scrollVerticalBy(1)
			return true, nil
		}
		if y >= s.vTrackY && y < s.vTrackY+s.vTrackH {
			grab := s.vThumbH / 2
			if y >= s.vThumbY && y < s.vThumbY+s.vThumbH {
				grab = y - s.vThumbY
			}
			t.scrollDrag = 'v'
			t.scrollGrab = grab
			t.scrollVerticalTo(y, grab)
			return true, t
		}
	}
	if s.hasH && y == s.hTrackY {
		if x == s.hTrackX-1 {
			t.scrollHorizontalBy(-1)
			return true, nil
		}
		if x == s.hTrackX+s.hTrackW {
			t.scrollHorizontalBy(1)
			return true, nil
		}
		if x >= s.hTrackX && x < s.hTrackX+s.hTrackW {
			grab := s.hThumbW / 2
			if x >= s.hThumbX && x < s.hThumbX+s.hThumbW {
				grab = x - s.hThumbX
			}
			t.scrollDrag = 'h'
			t.scrollGrab = grab
			t.scrollHorizontalTo(x, grab)
			return true, t
		}
	}
	return false, nil
}

func (t *columnLineTable) scrollVerticalTo(y, grab int) {
	s := &t.scroll
	if !s.hasV || s.vTrackH <= s.vThumbH {
		return
	}
	pos := y - s.vTrackY - grab
	pos = clampInt(pos, 0, s.vTrackH-s.vThumbH)
	rowOff := 0
	if s.vMaxOff > 0 {
		rowOff = pos * s.vMaxOff / (s.vTrackH - s.vThumbH)
	}
	t.scrollVerticalOffset(rowOff)
}

func (t *columnLineTable) scrollVerticalBy(delta int) {
	if !t.scroll.hasV {
		return
	}
	rowOff, _ := t.Table.GetOffset()
	t.scrollVerticalOffset(rowOff + delta)
}

func (t *columnLineTable) scrollVerticalOffset(rowOff int) {
	s := &t.scroll
	rowOff = clampInt(rowOff, 0, s.vMaxOff)
	_, colOff := t.Table.GetOffset()
	t.Table.SetOffset(rowOff, colOff)
	row, col := t.Table.GetSelection()
	start := t.fixedRows + rowOff
	end := start + s.vVisibleRows - 1
	if end >= t.Table.GetRowCount() {
		end = t.Table.GetRowCount() - 1
	}
	newRow := clampInt(row, start, end)
	if newRow != row {
		t.Table.Select(newRow, col)
	}
}

func (t *columnLineTable) scrollHorizontalTo(x, grab int) {
	s := &t.scroll
	if !s.hasH || s.hTrackW <= s.hThumbW {
		return
	}
	pos := x - s.hTrackX - grab
	pos = clampInt(pos, 0, s.hTrackW-s.hThumbW)
	targetX := 0
	maxPos := s.hTrackW - s.hThumbW
	if maxPos > 0 && s.hMaxOffX > 0 {
		targetX = pos * s.hMaxOffX / maxPos
	}
	bestOff := 0
	bestDiff := -1
	for off := 0; off < s.hScrollCols; off++ {
		ox := s.offsetXFor(off, t.fixedCols)
		d := ox - targetX
		if d < 0 {
			d = -d
		}
		if bestDiff < 0 || d < bestDiff {
			bestDiff = d
			bestOff = off
			if d == 0 {
				break
			}
		}
	}
	t.scrollHorizontalOffset(bestOff)
}

func (t *columnLineTable) scrollHorizontalBy(delta int) {
	if !t.scroll.hasH {
		return
	}
	_, colOff := t.Table.GetOffset()
	t.scrollHorizontalOffset(colOff + delta)
}

func (t *columnLineTable) scrollHorizontalOffset(colOff int) {
	s := &t.scroll
	if s.hScrollCols <= 0 {
		return
	}
	colOff = clampInt(colOff, 0, s.hScrollCols-1)
	rowOff, _ := t.Table.GetOffset()
	t.Table.SetOffset(rowOff, colOff)
	row, col := t.Table.GetSelection()
	if col >= t.fixedCols {
		newCol := clampInt(t.fixedCols+colOff, t.fixedCols, t.Table.GetColumnCount()-1)
		if newCol != col {
			t.Table.Select(row, newCol)
		}
	}
}
