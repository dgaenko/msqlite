package ui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"msqlite/internal/db"
)

type filterOperator struct {
	label string
	sql   string
}

var filterOperators = []filterOperator{
	{"=", "="},
	{"<>", "<>"},
	{">", ">"},
	{">=", ">="},
	{"<", "<"},
	{"<=", "<="},
	{"LIKE", "LIKE"},
	{"NOT LIKE", "NOT LIKE"},
	{"IS NULL", "IS NULL"},
	{"IS NOT NULL", "IS NOT NULL"},
}

const maxFilterConditions = 5

type filterCondition struct {
	col   int
	op    int
	value string
	logic int
	open  int
	close int
}

func cloneFilterConditions(src []filterCondition) []filterCondition {
	if len(src) == 0 {
		return nil
	}
	out := make([]filterCondition, len(src))
	copy(out, src)
	return out
}

func filterColumnIndexes(filter string, cols []db.Column) map[int]bool {
	out := make(map[int]bool)
	if strings.TrimSpace(filter) == "" || len(cols) == 0 {
		return out
	}
	names := make(map[string]int, len(cols))
	for i, c := range cols {
		names[strings.ToLower(c.Name)] = i
	}
	rs := []rune(filter)
	for i := 0; i < len(rs); {
		r := rs[i]
		if r == '\'' {
			i++
			for i < len(rs) {
				if rs[i] == '\'' {
					if i+1 < len(rs) && rs[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			continue
		}
		if r == '"' || r == '`' || r == '[' {
			closeRune := r
			if r == '[' {
				closeRune = ']'
			}
			i++
			start := i
			for i < len(rs) && rs[i] != closeRune {
				i++
			}
			token := string(rs[start:i])
			if i < len(rs) {
				i++
			}
			if idx, ok := names[strings.ToLower(token)]; ok {
				out[idx] = true
			}
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$' {
			start := i
			for i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]) || rs[i] == '_' || rs[i] == '$') {
				i++
			}
			token := string(rs[start:i])
			if idx, ok := names[strings.ToLower(token)]; ok {
				out[idx] = true
			}
			continue
		}
		i++
	}
	return out
}

func styleFilterDropDown(dd *arrowDropDown) {
	dd.SetTextOptions(" ", "", " ", "", "")
	dd.SetLabelColor(colDialogTitle)
	dd.SetBackgroundColor(colDialogBg)
	dd.SetFieldBackgroundColor(colFieldBg)
	dd.SetFieldTextColor(colText)
	dd.SetListStyles(
		tcell.StyleDefault.Foreground(colDialogFg).Background(colDialogBg),
		tcell.StyleDefault.Foreground(colSelFg).Background(colSelBg).Bold(true),
	)
}

func styleFilterInput(f *tview.InputField) {
	f.SetLabelColor(colDialogTitle)
	f.SetBackgroundColor(colDialogBg)
	f.SetFieldBackgroundColor(colFieldBg)
	f.SetFieldTextColor(colText)
	f.SetPlaceholderStyle(tcell.StyleDefault.Foreground(colDim).Background(colFieldBg).Italic(true))
}

func buildFilterExpr(cols []db.Column, conditions []*filterCondition) string {
	var expr strings.Builder
	for _, c := range conditions {
		if c.col < 0 || c.col >= len(cols) || c.op < 0 || c.op >= len(filterOperators) {
			continue
		}
		column := db.QuoteIdent(cols[c.col].Name)
		op := filterOperators[c.op].sql
		var part string
		if op == "IS NULL" || op == "IS NOT NULL" {
			part = column + " " + op
		} else {
			value := strings.TrimSpace(c.value)
			if value == "" {
				continue
			}
			escaped := strings.ReplaceAll(value, "'", "''")
			literal := "'" + escaped + "'"
			if op == "LIKE" || op == "NOT LIKE" {
				if !strings.ContainsAny(value, "%_") {
					literal = "'%" + escaped + "%'"
				}
			}
			part = column + " " + op + " " + literal
		}
		if expr.Len() > 0 {
			if c.logic == 1 {
				expr.WriteString(" OR ")
			} else {
				expr.WriteString(" AND ")
			}
		}
		open := clampInt(c.open, 0, 2)
		close := clampInt(c.close, 0, 2)
		expr.WriteString(strings.Repeat("(", open))
		expr.WriteString(part)
		expr.WriteString(strings.Repeat(")", close))
	}
	return expr.String()
}

func (a *App) filterDialog(p *DataPage) {
	if len(p.cols) == 0 {
		return
	}
	names := make([]string, len(p.cols))
	for i, c := range p.cols {
		names[i] = c.Name
	}
	ops := make([]string, len(filterOperators))
	for i, op := range filterOperators {
		ops[i] = op.label
	}

	defaultCol := p.selCol - 1
	if defaultCol < 0 || defaultCol >= len(names) {
		defaultCol = 0
	}
	conditions := make([]*filterCondition, 0, maxFilterConditions)
	for _, c := range p.filterConds {
		cc := c
		conditions = append(conditions, &cc)
	}
	if len(conditions) == 0 {
		conditions = append(conditions, &filterCondition{col: defaultCol})
	}

	rawField := tview.NewInputField().SetLabel("WHERE: ").SetLabelWidth(7)
	rawField.SetText(p.filter)
	rawField.SetPlaceholder(tr("выражение WHERE"))
	rawField.SetFieldWidth(0)
	styleFilterInput(rawField)

	rowsFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	var (
		content                  *tview.Flex
		chain                    []tview.Primitive
		rowDropdowns             []*arrowDropDown
		rowCols                  []*arrowDropDown
		addBtn, okBtn, cancelBtn *dialogBtn
		rebuildRows              func()
		addCondition             func()
		removeCondition          func(int)
	)

	buildExpr := func() string {
		return buildFilterExpr(p.cols, conditions)
	}
	syncExpr := func() {
		rawField.SetText(buildExpr())
	}
	moveFocus := func(from tview.Primitive, delta int) {
		if len(chain) == 0 {
			return
		}
		idx := 0
		for i, w := range chain {
			if w == from {
				idx = i
				break
			}
		}
		next := (idx + delta) % len(chain)
		if next < 0 {
			next += len(chain)
		}
		a.app.SetFocus(chain[next])
	}
	navFrom := func(from tview.Primitive, key tcell.Key) bool {
		switch key {
		case tcell.KeyTab:
			moveFocus(from, 1)
			return true
		case tcell.KeyBacktab:
			moveFocus(from, -1)
			return true
		}
		return false
	}
	snapshot := func() []filterCondition {
		out := make([]filterCondition, len(conditions))
		for i, c := range conditions {
			out[i] = *c
		}
		return out
	}

	hintView := tview.NewTextView().SetDynamicColors(true)
	hintView.SetBackgroundColor(colDialogBg)
	hintView.SetTextColor(colDialogDim)
	hintView.SetWrap(false)
	hintView.SetText("[" + colorName(colDialogDim) + "]" + tr("И/ИЛИ · ( ) — группы · «Добавить» — условие · WHERE — вручную") + "[-:-:-]")

	apply := func() {
		expr := strings.TrimSpace(rawField.GetText())
		built := strings.TrimSpace(buildExpr())
		conds := snapshot()
		a.closeDialog()
		p.applyFilter(expr)
		if p.filter == expr {
			if expr == "" {
				p.filterConds = nil
			} else if expr == built {
				p.filterConds = conds
			} else {
				p.filterConds = nil
			}
		}
	}

	addBtn = dialogButton("Добавить", false, func() {
		if addCondition != nil {
			addCondition()
		}
	})
	okBtn = dialogButton("OK", true, apply)
	cancelBtn = dialogButton("Отмена", false, a.closeDialog)
	for _, b := range []*dialogBtn{addBtn, okBtn, cancelBtn} {
		b := b
		b.SetExitFunc(func(key tcell.Key) { navFrom(b, key) })
	}
	rawField.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			apply()
			return
		}
		navFrom(rawField, key)
	})

	rebuildRows = func() {
		rowsFlex.Clear()
		chain = chain[:0]
		rowDropdowns = rowDropdowns[:0]
		rowCols = rowCols[:0]
		for i, c := range conditions {
			ii := i
			c.col = clampInt(c.col, 0, len(names)-1)
			c.op = clampInt(c.op, 0, len(ops)-1)
			row := tview.NewFlex()
			var rowChain []tview.Primitive
			openToggle := newParenToggle('(', clampInt(c.open, 0, 2), func(n int) {
				conditions[ii].open = n
				syncExpr()
			})
			openToggle.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
				switch ev.Key() {
				case tcell.KeyEnter:
					openToggle.Toggle()
					return nil
				case tcell.KeyRune:
					if ev.Rune() == ' ' {
						openToggle.Toggle()
						return nil
					}
				case tcell.KeyTab:
					navFrom(openToggle, tcell.KeyTab)
					return nil
				case tcell.KeyBacktab:
					navFrom(openToggle, tcell.KeyBacktab)
					return nil
				}
				return ev
			})
			if i == 0 {
				where := tview.NewTextView()
				where.SetBackgroundColor(colDialogBg)
				where.SetTextColor(colDialogTitle)
				where.SetText(tr("Где"))
				row.AddItem(where, 5, 0, false)
			} else {
				logicDD := newArrowDropDown("", 0)
				logicDD.SetOptions([]string{tr("И"), tr("ИЛИ")}, nil)
				logicDD.SetCurrentOption(clampInt(c.logic, 0, 1))
				styleFilterDropDown(logicDD)
				logicDD.SetSelectedFunc(func(_ string, idx int) {
					if idx >= 0 {
						conditions[ii].logic = idx
					}
					syncExpr()
				})
				logicDD.SetFinishedFunc(func(key tcell.Key) { navFrom(logicDD, key) })
				rowDropdowns = append(rowDropdowns, logicDD)
				rowChain = append(rowChain, logicDD)
				row.AddItem(logicDD, 5, 0, true)
			}
			rowChain = append(rowChain, openToggle)
			row.AddItem(openToggle, 2, 0, true)

			colDD := newArrowDropDown(tr("Кол: "), 5)
			colDD.SetOptions(names, nil)
			colDD.SetCurrentOption(c.col)
			styleFilterDropDown(colDD)
			colDD.SetSelectedFunc(func(_ string, idx int) {
				if idx >= 0 {
					conditions[ii].col = idx
				}
				syncExpr()
			})
			colDD.SetFinishedFunc(func(key tcell.Key) { navFrom(colDD, key) })
			rowDropdowns = append(rowDropdowns, colDD)
			rowCols = append(rowCols, colDD)
			rowChain = append(rowChain, colDD)
			row.AddItem(colDD, 20, 0, true)

			opDD := newArrowDropDown(tr("Оп: "), 4)
			opDD.SetOptions(ops, nil)
			opDD.SetCurrentOption(c.op)
			styleFilterDropDown(opDD)
			opDD.SetSelectedFunc(func(_ string, idx int) {
				if idx >= 0 {
					conditions[ii].op = idx
				}
				syncExpr()
			})
			opDD.SetFinishedFunc(func(key tcell.Key) { navFrom(opDD, key) })
			rowDropdowns = append(rowDropdowns, opDD)
			rowChain = append(rowChain, opDD)
			row.AddItem(opDD, 16, 0, true)

			valueField := tview.NewInputField().SetLabel(tr("Знач: ")).SetLabelWidth(6).SetText(c.value)
			styleFilterInput(valueField)
			valueField.SetPlaceholder(tr("значение"))
			valueField.SetChangedFunc(func(text string) {
				conditions[ii].value = text
				syncExpr()
			})
			valueField.SetDoneFunc(func(key tcell.Key) {
				if key == tcell.KeyEnter {
					apply()
					return
				}
				navFrom(valueField, key)
			})
			rowChain = append(rowChain, valueField)
			row.AddItem(valueField, 0, 1, true)

			closeToggle := newParenToggle(')', clampInt(c.close, 0, 2), func(n int) {
				conditions[ii].close = n
				syncExpr()
			})
			closeToggle.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
				switch ev.Key() {
				case tcell.KeyEnter:
					closeToggle.Toggle()
					return nil
				case tcell.KeyRune:
					if ev.Rune() == ' ' {
						closeToggle.Toggle()
						return nil
					}
				case tcell.KeyTab:
					navFrom(closeToggle, tcell.KeyTab)
					return nil
				case tcell.KeyBacktab:
					navFrom(closeToggle, tcell.KeyBacktab)
					return nil
				}
				return ev
			})
			rowChain = append(rowChain, closeToggle)
			row.AddItem(closeToggle, 2, 0, true)

			if i > 0 {
				removeBtn := dialogButton("×", false, func() {
					if removeCondition != nil {
						removeCondition(ii)
					}
				})
				removeBtn.SetExitFunc(func(key tcell.Key) { navFrom(removeBtn, key) })
				rowChain = append(rowChain, removeBtn)
				row.AddItem(removeBtn, 5, 0, true)
			} else {
				row.AddItem(nil, 5, 0, false)
			}
			chain = append(chain, rowChain...)
			rowsFlex.AddItem(row, 1, 0, false)
		}
		chain = append(chain, rawField)
		addBtn.SetDisabled(len(conditions) >= maxFilterConditions)
		if len(conditions) < maxFilterConditions {
			chain = append(chain, addBtn)
		}
		chain = append(chain, okBtn, cancelBtn)
		if content != nil {
			content.ResizeItem(rowsFlex, len(conditions), 0)
			a.resizeDialog(10 + len(conditions))
		}
	}

	addCondition = func() {
		if len(conditions) >= maxFilterConditions {
			return
		}
		conditions = append(conditions, &filterCondition{col: defaultCol})
		rebuildRows()
		syncExpr()
		if len(rowCols) > 0 {
			a.app.SetFocus(rowCols[len(rowCols)-1])
		}
	}

	removeCondition = func(idx int) {
		if idx <= 0 || idx >= len(conditions) {
			return
		}
		conditions = append(conditions[:idx], conditions[idx+1:]...)
		rebuildRows()
		syncExpr()
		if len(rowCols) > 0 {
			target := idx
			if target >= len(rowCols) {
				target = len(rowCols) - 1
			}
			a.app.SetFocus(rowCols[target])
		} else {
			a.app.SetFocus(rawField)
		}
	}

	head := tview.NewTextView().SetDynamicColors(true)
	head.SetBackgroundColor(colDialogBg)
	head.SetTextColor(colDialogFg)
	head.SetWrap(false)
	head.SetText(fmt.Sprintf("[%s::b]WHERE[-:-:-]  [%s]%s[-:-:-]",
		colorName(colDialogTitle), colorName(colDialogDim), esc(trf("· конструктор для %s", p.obj.Name))))

	content = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(head, 1, 0, false).
		AddItem(rowsFlex, len(conditions), 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(rawField, 1, 0, true).
		AddItem(hintView, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(dialogButtonRow(addBtn, okBtn, cancelBtn), 1, 0, false)
	outer := tview.NewFlex().
		AddItem(nil, 2, 0, false).
		AddItem(content, 0, 1, true).
		AddItem(nil, 2, 0, false)

	rebuildRows()
	a.showFramedDialog(trf("Фильтр · %s", p.obj.Name), outer, 100, 10+len(conditions), okBtn)
	a.dialogEscape = func() bool {
		for _, dd := range rowDropdowns {
			if dd.IsOpen() {
				return true
			}
		}
		return false
	}
}
