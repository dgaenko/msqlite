package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestArrowDropDown(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(20, 3)

	dd := newArrowDropDown("L: ", 3)
	dd.SetOptions([]string{"a", "longer option"}, nil)
	dd.SetCurrentOption(0)
	dd.SetRect(0, 0, 20, 1)
	dd.Draw(screen)

	last, _, _, _ := screen.GetContent(19, 0)
	if last != '▾' {
		t.Fatalf("arrow at field end = %q, want ▾", last)
	}
	next, _, _, _ := screen.GetContent(4, 0)
	if next == '▾' {
		t.Fatal("arrow is drawn immediately after the option text")
	}
	value, _, _, _ := screen.GetContent(3, 0)
	if value != 'a' {
		t.Fatalf("value at field start = %q, want a", value)
	}
}
