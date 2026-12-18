package ui

import (
	"math"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	defaultSplitRatio = 0.4
	minSplitRatio     = 0.05
	maxSplitRatio     = 0.95
	minSplitCols      = 4
)

// splitView is a horizontal tview.Flex with two panels whose width can be
// changed by dragging the border between them with the mouse.
type splitView struct {
	*tview.Flex
	left, right tview.Primitive
	ratio       float64
	leftWidth   int
	dragging    bool
	dragOffset  int
	skipClick   bool
	scroll      [2]panelScroll
	scrollDrag  byte
	scrollGrab  int
	onDone      func(float64)
}

func newSplitView(left, right tview.Primitive, ratio float64, onDone func(float64)) *splitView {
	s := &splitView{
		Flex:      tview.NewFlex(),
		left:      left,
		right:     right,
		ratio:     clampSplitRatio(ratio),
		onDone:    onDone,
		leftWidth: 0,
	}
	s.AddItem(left, 0, 2, true)
	s.AddItem(right, 0, 3, false)
	return s
}

func clampSplitRatio(r float64) float64 {
	if math.IsNaN(r) || r < minSplitRatio {
		return minSplitRatio
	}
	if r > maxSplitRatio {
		return maxSplitRatio
	}
	return r
}

func splitMin(avail int) int {
	m := minSplitCols
	if 2*m > avail {
		m = avail / 2
	}
	if m < 0 {
		m = 0
	}
	return m
}

func (s *splitView) Draw(screen tcell.Screen) {
	_, _, width, _ := s.GetInnerRect()
	if width > 0 {
		left := int(math.Round(s.ratio * float64(width)))
		min := splitMin(width)
		if left < min {
			left = min
		}
		if left > width-min {
			left = width - min
		}
		s.leftWidth = left
		s.Flex.ResizeItem(s.left, left, 0)
		s.Flex.ResizeItem(s.right, width-left, 0)
	}
	s.Flex.Draw(screen)
	s.drawPanelScrollbars(screen)
}

func (s *splitView) resizeTo(x int) {
	bx, _, width, _ := s.GetInnerRect()
	if width <= 0 {
		return
	}
	left := x - bx
	min := splitMin(width)
	if left < min {
		left = min
	}
	if left > width-min {
		left = width - min
	}
	next := clampSplitRatio(float64(left) / float64(width))
	if next != s.ratio {
		s.ratio = next
		s.leftWidth = left
	}
}

func (s *splitView) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	return s.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		if s.skipClick {
			s.skipClick = false
			if action == tview.MouseLeftClick {
				return true, nil
			}
		}
		x, y := event.Position()
		bx, by, bw, bh := s.GetInnerRect()
		inPanels := x >= bx && x < bx+bw && y >= by && y < by+bh

		if s.dragging {
			switch action {
			case tview.MouseMove:
				if event.Buttons()&tcell.ButtonPrimary != 0 {
					s.resizeTo(x - s.dragOffset)
				}
				return true, s
			case tview.MouseLeftUp:
				s.dragging = false
				s.skipClick = true
				if s.onDone != nil {
					s.onDone(s.ratio)
				}
				return true, nil
			default:
				return true, s
			}
		}
		if s.scrollDrag != 0 {
			switch action {
			case tview.MouseMove:
				if event.Buttons()&tcell.ButtonPrimary != 0 {
					s.scrollPanelTo(int(s.scrollDrag-1), y, s.scrollGrab)
				}
				return true, s
			case tview.MouseLeftUp:
				s.scrollDrag = 0
				s.skipClick = true
				return true, nil
			default:
				return true, s
			}
		}

		if inPanels && action == tview.MouseLeftDown {
			if handled, capture := s.startPanelScroll(x, y); handled {
				return true, capture
			}
		}
		if inPanels && action == tview.MouseLeftDown && s.leftWidth > 0 {
			boundary := bx + s.leftWidth
			if x >= boundary-1 && x <= boundary {
				s.dragging = true
				s.dragOffset = x - boundary
				return true, s
			}
		}

		return s.Flex.MouseHandler()(action, event, setFocus)
	})
}
