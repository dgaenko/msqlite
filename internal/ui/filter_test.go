package ui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"msqlite/internal/db"
)

func TestBuildFilterExpr(t *testing.T) {
	cols := []db.Column{{Name: "id"}, {Name: "name"}}
	conds := []*filterCondition{
		{col: 0, op: 0, value: "1"},
		{col: 1, op: 6, value: "ab", logic: 0},
	}
	if got := buildFilterExpr(cols, conds); got != `"id" = '1' AND "name" LIKE '%ab%'` {
		t.Fatalf("AND expr = %q", got)
	}
	conds[1].logic = 1
	if got := buildFilterExpr(cols, conds); got != `"id" = '1' OR "name" LIKE '%ab%'` {
		t.Fatalf("OR expr = %q", got)
	}
	grouped := []*filterCondition{
		{col: 0, op: 0, value: "1", logic: 1, open: 1},
		{col: 1, op: 6, value: "ab", logic: 1, close: 1},
		{col: 0, op: 9},
	}
	if got := buildFilterExpr(cols, grouped); got != `("id" = '1' OR "name" LIKE '%ab%') AND "id" IS NOT NULL` {
		t.Fatalf("grouped expr = %q", got)
	}
}

func TestFilterColumnIndexes(t *testing.T) {
	cols := []db.Column{{Name: "id"}, {Name: "name"}, {Name: "note"}}
	got := filterColumnIndexes(`"name" LIKE '%id%' AND "note" IS NULL`, cols)
	if !got[1] || !got[2] || got[0] {
		t.Fatalf("filtered columns = %v, want name and note only", got)
	}
}

func TestDataPageFilteredColumnMark(t *testing.T) {
	oldTitle, oldBlob := colTitle, colBlob
	colTitle, colBlob = tcell.ColorYellow, tcell.ColorFuchsia
	defer func() { colTitle, colBlob = oldTitle, oldBlob }()
	obj := db.Object{Name: "items", Type: "table"}
	p := &DataPage{
		app:       &App{colLines: true},
		obj:       obj,
		cols:      []db.Column{{Name: "id"}, {Name: "name"}},
		rows:      []db.Row{{{Text: "1"}, {Text: "x"}}},
		filter:    `"name" = 'x'`,
		order:     -1,
		colWidths: make(map[int]int),
	}
	p.setObject(obj)
	p.build()
	p.populate()
	if cell := p.table.GetCell(0, 2); !strings.Contains(cell.Text, "⏚") || headerColor(cell) != colBlob {
		t.Fatalf("filtered column header = %q color=%v, want ⏚ and %v", cell.Text, headerColor(cell), colBlob)
	}
	if id := p.table.GetCell(0, 1); strings.Contains(id.Text, "⏚") || headerColor(id) != colTitle {
		t.Fatalf("unfiltered column header = %q color=%v, want plain and %v", id.Text, headerColor(id), colTitle)
	}
}

func TestCloneFilterConditions(t *testing.T) {
	src := []filterCondition{{col: 1, op: 2, value: "x", logic: 1}}
	clone := cloneFilterConditions(src)
	clone[0].value = "y"
	if src[0].value != "x" {
		t.Fatal("cloneFilterConditions shares backing array")
	}
}

func headerColor(cell *tview.TableCell) tcell.Color {
	fg, _, _ := cell.Style.Decompose()
	return fg
}
