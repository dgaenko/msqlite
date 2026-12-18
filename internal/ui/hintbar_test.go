package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestHintCellIndexAt(t *testing.T) {
	if got := hintCellIndexAt(0, 80, 11); got != 0 {
		t.Fatalf("index at 0 = %d, want 0", got)
	}
	if got := hintCellIndexAt(7, 80, 11); got != 0 {
		t.Fatalf("index at 7 = %d, want 0", got)
	}
	if got := hintCellIndexAt(8, 80, 11); got != 1 {
		t.Fatalf("index at 8 = %d, want 1", got)
	}
	if got := hintCellIndexAt(24, 80, 11); got != 3 {
		t.Fatalf("index at 24 = %d, want 3", got)
	}
	if got := hintCellIndexAt(79, 80, 11); got != 10 {
		t.Fatalf("index at 79 = %d, want 10", got)
	}
	if got := hintCellIndexAt(80, 80, 11); got != -1 {
		t.Fatalf("index at 80 = %d, want -1", got)
	}
}

func TestHintKeyEvent(t *testing.T) {
	ev := hintKeyEvent("F10")
	if ev == nil || ev.Key() != tcell.KeyF10 {
		t.Fatalf("F10 event = %v", ev)
	}
	if ev := hintKeyEvent("/"); ev == nil || ev.Key() != tcell.KeyRune || ev.Rune() != '/' {
		t.Fatalf("slash event = %v", ev)
	}
	if ev := hintKeyEvent("^R"); ev == nil || ev.Key() != tcell.KeyCtrlR {
		t.Fatalf("^R event = %v", ev)
	}
	if ev := hintKeyEvent("Alt+Enter"); ev == nil || ev.Key() != tcell.KeyEnter || ev.Modifiers()&tcell.ModAlt == 0 {
		t.Fatalf("Alt+Enter event = %v", ev)
	}
}
