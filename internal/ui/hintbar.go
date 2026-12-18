package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// hintView is a footer bar whose cells always span the full available width.
type hintView struct {
	*tview.TextView
	app   *App
	pairs []string
}

func newHintView(app *App) *hintView {
	v := &hintView{TextView: tview.NewTextView().SetDynamicColors(true), app: app}
	v.SetBackgroundColor(colHintBg)
	v.SetTextColor(colHintFg)
	return v
}

func (v *hintView) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	return v.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		if action != tview.MouseLeftClick || v.app == nil {
			return false, nil
		}
		x, y := event.Position()
		if !v.InRect(x, y) {
			return false, nil
		}
		bx, _, bw, _ := v.GetRect()
		index := hintCellIndexAt(x-bx, bw, len(v.pairs)/2)
		if index < 0 || index*2 >= len(v.pairs) {
			return false, nil
		}
		v.app.clickHint(v.pairs[index*2])
		return true, nil
	})
}

func hintCellIndexAt(x, width, count int) int {
	if x < 0 || width <= 0 || count <= 0 {
		return -1
	}
	cell := width / count
	extra := width % count
	pos := 0
	for i := 0; i < count; i++ {
		w := cell
		if i < extra {
			w++
		}
		if x >= pos && x < pos+w {
			return i
		}
		pos += w
	}
	return -1
}

func hintKeyEvent(key string) *tcell.EventKey {
	switch key {
	case "Esc":
		return tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	case "Enter":
		return tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	case "Tab":
		return tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)
	case "Ins":
		return tcell.NewEventKey(tcell.KeyInsert, 0, tcell.ModNone)
	case "Del":
		return tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone)
	case "Bksp":
		return tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone)
	case "PgUp":
		return tcell.NewEventKey(tcell.KeyPgUp, 0, tcell.ModNone)
	case "PgDn":
		return tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone)
	case "↑":
		return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	case "↓":
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	case "←":
		return tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone)
	case "→":
		return tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)
	case "Tab/↑↓", "↑/↓":
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	case "PgUp/PgDn":
		return tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone)
	case "Alt+↑↓":
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModAlt)
	case "Alt+Enter":
		return tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModAlt)
	case "^R":
		return tcell.NewEventKey(tcell.KeyCtrlR, 0, tcell.ModCtrl)
	case "Ctrl+Space":
		return tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl)
	case "/":
		return tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone)
	}
	if strings.HasPrefix(key, "F") {
		if n, err := strconv.Atoi(key[1:]); err == nil && n >= 1 && n <= 12 {
			return tcell.NewEventKey(tcell.KeyF1+tcell.Key(n-1), 0, tcell.ModNone)
		}
	}
	if strings.HasPrefix(key, "Ctrl+") && len(key) == 6 {
		ch := key[5]
		if ch >= 'A' && ch <= 'Z' {
			return tcell.NewEventKey(tcell.KeyCtrlA+tcell.Key(ch-'A'), 0, tcell.ModCtrl)
		}
	}
	if strings.HasPrefix(key, "Alt+") {
		r := []rune(key[4:])
		if len(r) == 1 {
			return tcell.NewEventKey(tcell.KeyRune, r[0], tcell.ModAlt)
		}
	}
	return nil
}

func (a *App) clickHint(key string) {
	if a == nil || a.app == nil {
		return
	}
	ev := hintKeyEvent(key)
	if ev == nil {
		return
	}
	if a.currentPage == pageSQL && a.sql != nil {
		switch key {
		case "Enter":
			a.sql.execute()
			return
		case "Alt+Enter", "Alt+↑↓":
			a.app.SetFocus(a.sql.input)
		}
	}
	if out := a.onKey(ev); out != nil {
		if focus := a.app.GetFocus(); focus != nil {
			if handler := focus.InputHandler(); handler != nil {
				handler(out, func(p tview.Primitive) { a.app.SetFocus(p) })
			}
		}
	}
}

// SetHints stores key/label pairs (key1, label1, key2, label2, ...).
func (v *hintView) SetHints(pairs ...string) {
	v.pairs = pairs
	v.refresh()
}

func (v *hintView) refresh() {
	width := 80
	if _, _, w, _ := v.GetRect(); w > 0 {
		width = w
	}
	v.TextView.SetText(hintBarWidth(width, v.pairs...))
}

func (v *hintView) Draw(screen tcell.Screen) {
	v.refresh()
	v.TextView.Draw(screen)
}

// hintBarWidth lays key/label pairs out in equal-width cells filling width.
func hintBarWidth(width int, pairs ...string) string {
	n := len(pairs) / 2
	if width <= 0 || n == 0 {
		return ""
	}
	cell := width / n
	extra := width % n
	var b strings.Builder
	for i := 0; i < n; i++ {
		w := cell
		if i < extra {
			w++
		}
		b.WriteString(hintCell(pairs[i*2], pairs[i*2+1], w))
	}
	return b.String()
}

func hintCell(key, label string, width int) string {
	if width <= 0 {
		return ""
	}
	key = tr(key)
	label = tr(label)

	maxKey := width - 2
	if maxKey < 1 {
		maxKey = width
	}
	if tview.TaggedStringWidth(key) > maxKey {
		key = fitHintText(key, maxKey)
	}
	keyText := fmt.Sprintf("[%s:%s]%s[-:-:-]", colorName(colKeyFg), colorName(colKeyBg), key)
	keyWidth := tview.TaggedStringWidth(keyText)

	content := keyText
	if room := width - keyWidth - 1; room > 0 {
		content += " " + fitHintText(label, room)
	}

	used := tview.TaggedStringWidth(content)
	if used >= width {
		return content
	}
	pad := width - used
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + content + strings.Repeat(" ", right)
}

func fitHintText(s string, width int) string {
	if width <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return string(r[:width-1]) + "…"
}
