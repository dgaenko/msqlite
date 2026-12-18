package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func screenRow(screen tcell.Screen, y, width int) string {
	row := make([]rune, 0, width)
	for x := 0; x < width; x++ {
		r, _, _, _ := screen.GetContent(x, y)
		row = append(row, r)
	}
	return string(row)
}

func TestEditFrameTitleStyle(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(40, 10)
	prevTheme := activeTheme
	activeTheme = themeMC
	defer func() { activeTheme = prevTheme }()

	f := newEditFrame("Имя модалки", tview.NewTextView())
	f.SetRect(0, 0, 26, 8)
	f.Draw(screen)

	got := screenRow(screen, 0, 26)
	want := "╔════╡ Имя модалки ╞═════╗"
	if got != want {
		t.Fatalf("title row = %q, want %q", got, want)
	}

	activeTheme = themeDOSBlue
	f.Draw(screen)
	got = screenRow(screen, 0, 26)
	want = "┌────┤ Имя модалки ├─────┐"
	if got != want {
		t.Fatalf("DOS Blue title row = %q, want %q", got, want)
	}
}

func TestWindowTitle(t *testing.T) {
	if got := windowTitle(" Базы и папки ", true); got != "╡ Базы и папки ╞" {
		t.Fatalf("active title = %q", got)
	}
	if got := windowTitle("Таблицы", false); got != "┤ Таблицы ├" {
		t.Fatalf("inactive title = %q", got)
	}
}

func TestHelpTextPadding(t *testing.T) {
	p := newHelpPage(&App{})
	p.text.SetRect(0, 0, 20, 10)
	x, y, w, h := p.text.GetInnerRect()
	if x != 2 || y != 2 || w != 16 || h != 6 {
		t.Fatalf("help inner rect = (%d,%d,%d,%d), want (2,2,16,6)", x, y, w, h)
	}
}

func TestHelpScrollbar(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(60, 14)
	p := newHelpPage(&App{})
	p.root.SetRect(0, 0, 60, 14)
	p.root.Draw(screen)
	if !p.view.scroll.has {
		t.Fatal("help scrollbar not shown")
	}
	ps := p.view.scroll
	handler := p.view.MouseHandler()
	down := tcell.NewEventMouse(ps.x, ps.y+ps.h-1, tcell.ButtonPrimary, tcell.ModNone)
	if consumed, capture := handler(tview.MouseLeftDown, down, func(tview.Primitive) {}); !consumed || capture != p.view {
		t.Fatalf("help scrollbar press not captured: consumed=%v capture=%v", consumed, capture)
	}
	up := tcell.NewEventMouse(ps.x, ps.y+ps.h-1, tcell.ButtonNone, tcell.ModNone)
	handler(tview.MouseLeftUp, up, func(tview.Primitive) {})
	if row, _ := p.text.GetScrollOffset(); row == 0 {
		t.Fatal("help scrollbar did not scroll text")
	}
	p.root.Draw(screen)
	if p.view.scroll.thumbY <= ps.thumbY {
		t.Fatalf("help scrollbar thumb did not move: before=%d after=%d", ps.thumbY, p.view.scroll.thumbY)
	}
}

func TestDialogButtonActiveStyleAndArrows(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(20, 3)
	oldOKBg, oldOKFg, oldOKSel := colOKBg, colOKFg, colOKSelFg
	colOKBg, colOKFg, colOKSelFg = tcell.ColorBlue, tcell.ColorWhite, tcell.ColorYellow
	defer func() { colOKBg, colOKFg, colOKSelFg = oldOKBg, oldOKFg, oldOKSel }()

	btn := dialogButton("OK", true, nil)
	btn.SetRect(0, 0, 10, 1)
	btn.Focus(func(tview.Primitive) {})
	btn.Draw(screen)
	row := screenRow(screen, 0, 10)
	if row != "▶   OK   ◀" {
		t.Fatalf("active button = %q, want %q", row, "▶   OK   ◀")
	}
	for x := 0; x < 10; x++ {
		_, _, style, _ := screen.GetContent(x, 0)
		_, sbg, _ := style.Decompose()
		if sbg != tcell.ColorBlue {
			t.Fatalf("button background at %d = %v, want blue", x, sbg)
		}
	}

	var exitKey tcell.Key
	btn.SetExitFunc(func(key tcell.Key) { exitKey = key })
	h := btn.InputHandler()
	h(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
	if exitKey != tcell.KeyTab {
		t.Fatalf("right arrow -> %v, want Tab", exitKey)
	}
	h(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone), func(tview.Primitive) {})
	if exitKey != tcell.KeyBacktab {
		t.Fatalf("left arrow -> %v, want Backtab", exitKey)
	}
}

func TestStructureTextPadding(t *testing.T) {
	p := &StructurePage{app: &App{}}
	p.build()
	p.text.SetRect(0, 0, 20, 10)
	x, _, w, _ := p.text.GetInnerRect()
	if x != 2 || w != 16 {
		t.Fatalf("structure inner rect x=%d w=%d, want x=2 w=16", x, w)
	}
}
