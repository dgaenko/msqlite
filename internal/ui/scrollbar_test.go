package ui

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"msqlite/internal/db"
)

func TestDataPageScrollbars(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(60, 20)

	cols := make([]db.Column, 8)
	for i := range cols {
		cols[i] = db.Column{Name: fmt.Sprintf("column_%02d", i), Type: "TEXT"}
	}
	rows := make([]db.Row, 50)
	for r := range rows {
		row := make(db.Row, len(cols))
		for c := range row {
			row[c] = db.Cell{Text: fmt.Sprintf("value_%02d_%02d", r, c)}
		}
		rows[r] = row
	}
	obj := db.Object{Name: "items", Type: "table"}
	d := &db.Database{Path: "/tmp/msqlite-scroll.db"}
	app := &App{colLines: true}
	p := &DataPage{
		app:       app,
		db:        d,
		obj:       obj,
		cols:      cols,
		rows:      rows,
		colWidths: make(map[int]int),
	}
	p.setObject(obj)
	p.build()
	p.populate()
	p.root.SetRect(0, 0, 60, 20)
	p.root.Draw(screen)
	tableOuterX, _, tableOuterW, _ := p.table.GetRect()
	tableInnerX, _, tableInnerW, _ := p.table.GetInnerRect()
	if tableInnerX != tableOuterX+2 || tableInnerW != tableOuterW-4 {
		t.Fatalf("table inner rect x=%d w=%d, want outer x=%d w=%d with border and 1-space horizontal padding", tableInnerX, tableInnerW, tableOuterX, tableOuterW)
	}

	if !p.grid.scroll.hasV || !p.grid.scroll.hasH {
		t.Fatalf("scrollbars not shown: %+v", p.grid.scroll)
	}
	if p.grid.scroll.vThumbH >= p.grid.scroll.vTrackH {
		t.Fatalf("vertical thumb not smaller than track: %+v", p.grid.scroll)
	}
	if p.grid.scroll.hThumbW >= p.grid.scroll.hTrackW {
		t.Fatalf("horizontal thumb not smaller than track: %+v", p.grid.scroll)
	}

	handler := p.grid.MouseHandler()
	sel := p.grid.scroll
	vX := sel.vTrackX
	vY := sel.vTrackY + sel.vTrackH - 1
	down := tcell.NewEventMouse(vX, vY, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != p.grid {
		t.Fatalf("vertical scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up := tcell.NewEventMouse(vX, vY, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if rowOff, _ := p.table.GetOffset(); rowOff == 0 {
		t.Fatal("vertical scrollbar did not scroll rows")
	}
	p.root.Draw(screen)
	if p.grid.scroll.vThumbY <= sel.vThumbY {
		t.Fatalf("vertical thumb did not move: before=%d after=%d", sel.vThumbY, p.grid.scroll.vThumbY)
	}

	sel = p.grid.scroll
	hX := sel.hTrackX + sel.hTrackW - 1
	hY := sel.hTrackY
	down = tcell.NewEventMouse(hX, hY, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != p.grid {
		t.Fatalf("horizontal scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up = tcell.NewEventMouse(hX, hY, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if _, colOff := p.table.GetOffset(); colOff == 0 {
		t.Fatal("horizontal scrollbar did not scroll columns")
	}
	p.root.Draw(screen)
	if p.grid.scroll.hThumbX <= sel.hThumbX {
		t.Fatalf("horizontal thumb did not move: before=%d after=%d", sel.hThumbX, p.grid.scroll.hThumbX)
	}
}

func TestDataPageEndHomeScrollbar(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(60, 20)

	cols := []db.Column{{Name: "id", Type: "INT"}, {Name: "name", Type: "TEXT"}}
	rows := make([]db.Row, 100)
	for i := range rows {
		rows[i] = db.Row{{Text: fmt.Sprintf("%d", i+1)}, {Text: fmt.Sprintf("row_%02d", i)}}
	}
	obj := db.Object{Name: "items", Type: "table"}
	p := &DataPage{
		app:       &App{colLines: true},
		obj:       obj,
		cols:      cols,
		rows:      rows,
		size:      100,
		total:     250,
		colWidths: make(map[int]int),
	}
	p.setObject(obj)
	p.build()
	p.populate()
	p.root.SetRect(0, 0, 60, 20)
	p.root.Draw(screen)
	if !p.grid.scroll.hasV {
		t.Fatal("vertical scrollbar not shown")
	}

	p.HandleKey(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone))
	if p.offset != 0 {
		t.Fatalf("End changed page offset to %d", p.offset)
	}
	p.root.Draw(screen)
	ps := p.grid.scroll
	wantBottom := ps.vTrackY + ps.vTrackH - ps.vThumbH
	if ps.vThumbY != wantBottom {
		t.Fatalf("End: thumbY = %d, want %d (%+v)", ps.vThumbY, wantBottom, ps)
	}

	p.HandleKey(tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModNone))
	p.root.Draw(screen)
	ps = p.grid.scroll
	if ps.vThumbY != ps.vTrackY {
		t.Fatalf("Home: thumbY = %d, want %d (%+v)", ps.vThumbY, ps.vTrackY, ps)
	}
}

func TestSQLPageScrollbars(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(70, 20)

	cols := make([]db.ResultColumn, 8)
	for i := range cols {
		cols[i] = db.ResultColumn{Name: fmt.Sprintf("column_%02d", i), Type: "TEXT"}
	}
	rows := make([]db.Row, 50)
	for r := range rows {
		row := make(db.Row, len(cols))
		for c := range row {
			row[c] = db.Cell{Text: fmt.Sprintf("value_%02d_%02d", r, c)}
		}
		rows[r] = row
	}
	p := &SQLPage{app: &App{colLines: true}, db: &db.Database{Name: "test.db"}}
	p.build()
	p.populate(&db.QueryResult{Columns: cols, Rows: rows, IsSelect: true})
	p.root.SetRect(0, 0, 70, 20)
	p.root.Draw(screen)
	if !p.grid.scroll.hasV || !p.grid.scroll.hasH {
		t.Fatalf("SQL result scrollbars not shown: %+v", p.grid.scroll)
	}

	handler := p.grid.MouseHandler()
	ps := p.grid.scroll
	down := tcell.NewEventMouse(ps.vTrackX, ps.vTrackY+ps.vTrackH-1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != p.grid {
		t.Fatalf("SQL vertical scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up := tcell.NewEventMouse(ps.vTrackX, ps.vTrackY+ps.vTrackH-1, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if rowOff, _ := p.table.GetOffset(); rowOff == 0 {
		t.Fatal("SQL vertical scrollbar did not scroll rows")
	}
}
