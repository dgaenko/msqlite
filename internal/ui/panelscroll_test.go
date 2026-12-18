package ui

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestMainPanelPaddingAndScrollbars(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(80, 20)

	a := &App{splitRatio: defaultSplitRatio}
	a.build()
	for i := 0; i < 40; i++ {
		a.dbList.AddItem(fmt.Sprintf("db_%02d", i), "", 0, nil)
	}
	a.table.SetCell(0, 0, tview.NewTableCell("name").SetSelectable(false))
	a.table.SetCell(0, 1, tview.NewTableCell("rows").SetSelectable(false))
	for i := 0; i < 40; i++ {
		a.table.SetCell(i+1, 0, tview.NewTableCell(fmt.Sprintf("table_%02d", i)))
		a.table.SetCell(i+1, 1, tview.NewTableCell("1"))
	}
	a.table.Select(1, 0)

	root := a.mainRoot()
	root.SetRect(0, 0, 80, 20)
	root.Draw(screen)

	listOuterX, _, _, listOuterH := a.dbList.GetRect()
	_, _, _, listInnerH := a.dbList.GetInnerRect()
	listInnerX, _, _, _ := a.dbList.GetInnerRect()
	if listInnerH != listOuterH-2-2 {
		t.Fatalf("list inner height = %d, want outer %d minus border and vertical padding", listInnerH, listOuterH)
	}
	if listInnerX != listOuterX+2 {
		t.Fatalf("list inner x = %d, want outer x %d plus border and left padding", listInnerX, listOuterX)
	}
	tableOuterX, _, _, tableOuterH := a.table.GetRect()
	tableInnerX, _, _, tableInnerH := a.table.GetInnerRect()
	if tableInnerH != tableOuterH-2-2 {
		t.Fatalf("table inner height = %d, want outer %d minus border and vertical padding", tableInnerH, tableOuterH)
	}
	if tableInnerX != tableOuterX+2 {
		t.Fatalf("table inner x = %d, want outer x %d plus border and left padding", tableInnerX, tableOuterX)
	}

	for i, name := range []string{"db list", "object table"} {
		ps := a.split.scroll[i]
		if !ps.has {
			t.Fatalf("%s scrollbar not shown", name)
		}
		if ps.thumbH >= ps.h {
			t.Fatalf("%s thumb not smaller than track: %+v", name, ps)
		}
	}

	sel := a.split.scroll[0]
	handler := a.split.MouseHandler()
	down := tcell.NewEventMouse(sel.x, sel.y+sel.h-1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != a.split {
		t.Fatalf("left scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up := tcell.NewEventMouse(sel.x, sel.y+sel.h-1, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if off, _ := a.dbList.GetOffset(); off == 0 {
		t.Fatal("left scrollbar did not scroll the list")
	}
	if a.dbList.GetCurrentItem() == 0 {
		t.Fatal("left scrollbar did not move the list selection")
	}

	root.Draw(screen)
	if a.split.scroll[0].thumbY <= sel.thumbY {
		t.Fatalf("left scrollbar thumb did not move: before=%d after=%d", sel.thumbY, a.split.scroll[0].thumbY)
	}

	sel = a.split.scroll[1]
	down = tcell.NewEventMouse(sel.x, sel.y+sel.h-1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != a.split {
		t.Fatalf("right scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up = tcell.NewEventMouse(sel.x, sel.y+sel.h-1, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if off, _ := a.table.GetOffset(); off == 0 {
		t.Fatal("right scrollbar did not scroll the table")
	}
	root.Draw(screen)
	if a.split.scroll[1].thumbY <= sel.thumbY {
		t.Fatalf("right scrollbar thumb did not move: before=%d after=%d", sel.thumbY, a.split.scroll[1].thumbY)
	}
}

func TestMainPanelEndScrollbar(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(80, 20)

	a := &App{splitRatio: defaultSplitRatio}
	a.build()
	for i := 0; i < 40; i++ {
		a.dbList.AddItem(fmt.Sprintf("db_%02d", i), "", 0, nil)
	}
	a.table.SetCell(0, 0, tview.NewTableCell("name").SetSelectable(false))
	for i := 0; i < 40; i++ {
		a.table.SetCell(i+1, 0, tview.NewTableCell(fmt.Sprintf("table_%02d", i)))
	}
	root := a.mainRoot()
	root.SetRect(0, 0, 80, 20)
	root.Draw(screen)

	a.dbList.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), func(tview.Primitive) {})
	a.table.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), func(tview.Primitive) {})
	root.Draw(screen)

	for i, tc := range []struct {
		name string
		prim any
	}{
		{"list", a.dbList},
		{"table", a.table},
	} {
		ps := a.split.scroll[i]
		if !ps.has {
			t.Fatalf("%s scrollbar missing", tc.name)
		}
		if ps.off != ps.maxOff {
			t.Fatalf("%s offset = %d, want %d (%+v)", tc.name, ps.off, ps.maxOff, ps)
		}
		if ps.thumbY != ps.y+ps.h-ps.thumbH {
			t.Fatalf("%s thumbY = %d, want %d (%+v)", tc.name, ps.thumbY, ps.y+ps.h-ps.thumbH, ps)
		}
	}
}
