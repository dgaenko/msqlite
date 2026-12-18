package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"msqlite/internal/db"
)

func TestColumnResizeDrag(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(40, 6)

	table := tview.NewTable()
	table.SetBorder(true)
	table.SetCell(0, 0, tview.NewTableCell("aaa").SetExpansion(1).SetMaxWidth(40))
	table.SetCell(0, 1, tview.NewTableCell("bbb").SetExpansion(1).SetMaxWidth(40))
	table.SetCell(1, 0, tview.NewTableCell("111").SetExpansion(1).SetMaxWidth(40))
	table.SetCell(1, 1, tview.NewTableCell("222").SetExpansion(1).SetMaxWidth(40))

	resized := -1
	grid := &columnLineTable{
		Table:   table,
		enabled: func() bool { return true },
		onResize: func(col, width int) {
			resized = width
			for r := 0; r < 2; r++ {
				table.GetCell(r, col).SetMaxWidth(width).SetExpansion(0)
			}
		},
	}
	grid.SetRect(0, 0, 40, 6)
	grid.Draw(screen)
	if len(grid.seps) == 0 {
		t.Fatal("no column separators")
	}
	sep := grid.seps[0]
	handler := grid.MouseHandler()

	down := tcell.NewEventMouse(sep.x, 1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != grid {
		t.Fatalf("separator press not captured: consumed=%v capture=%v", consumed, capture)
	}
	move := tcell.NewEventMouse(sep.x-3, 1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, _ := handler(tview.MouseMove, move, func(tview.Primitive) {}); !consumed {
		t.Fatal("drag move not consumed")
	}
	if resized != sep.width-3 {
		t.Fatalf("resized width = %d, want %d", resized, sep.width-3)
	}
	up := tcell.NewEventMouse(sep.x-3, 1, tcell.ButtonNone, tcell.ModNone)
	if consumed, _ := handler(tview.MouseLeftUp, up, func(tview.Primitive) {}); !consumed {
		t.Fatal("drag release not consumed")
	}
	click := tcell.NewEventMouse(sep.x-3, 1, tcell.ButtonNone, tcell.ModNone)
	if consumed, _ := handler(tview.MouseLeftClick, click, func(tview.Primitive) {}); !consumed {
		t.Fatal("click after drag was not swallowed")
	}
}

func TestDataPageColumnWidths(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(80, 20)

	d := &db.Database{Path: "/tmp/msqlite-test.db"}
	obj := db.Object{Name: "items", Type: "table"}
	cols := []db.Column{
		{Name: "id", Type: "INT"},
		{Name: "name", Type: "TEXT"},
		{Name: "tail", Type: "TEXT"},
	}
	app := &App{colLines: true}
	p := &DataPage{
		app:       app,
		db:        d,
		obj:       obj,
		cols:      cols,
		rows:      []db.Row{{{Text: "1"}, {Text: "hello"}, {Text: "end"}}},
		colWidths: make(map[int]int),
	}
	p.setObject(obj)
	p.build()
	p.populate()
	p.root.SetRect(0, 0, 80, 20)
	p.root.Draw(screen)
	if len(p.grid.seps) < 2 {
		t.Fatalf("no column separators: %+v", p.grid.seps)
	}
	sep := p.grid.seps[1]
	target := sep.width + 5
	p.setColumnWidth(sep.col, target)
	p.root.Draw(screen)
	if got := p.grid.seps[1].width; got != target {
		t.Fatalf("resized column width = %d, want %d", got, target)
	}

	p2 := newDataPage(app, d, obj, cols, 100)
	p2.rows = p.rows
	p2.populate()
	p2.root.SetRect(0, 0, 80, 20)
	p2.root.Draw(screen)
	if got := p2.grid.seps[1].width; got != target {
		t.Fatalf("restored column width = %d, want %d", got, target)
	}

	p.setColumnWidth(sep.col, 1)
	p.root.Draw(screen)
	if got := p.grid.seps[1].width; got != minColumnWidth {
		t.Fatalf("minimum column width = %d, want %d", got, minColumnWidth)
	}
}
