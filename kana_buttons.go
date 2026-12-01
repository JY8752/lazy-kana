package main

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type kanaButtonsState struct {
	row, column int
	pressed     rune
}

const (
	kanaButtonWidth   = 4
	kanaButtonColumns = 5
	kanaButtonGap     = 2
)

type kanaButtonsLayout struct {
	banks, rowsPerBank     int
	columnStep, rowStep    int
	buttonHeight           int
	gridHeight, bodyHeight int
	dotCellWidth           int
}

func (l kanaButtonsLayout) bankWidth() int {
	return (kanaButtonColumns-1)*l.columnStep + kanaButtonWidth
}

func (l kanaButtonsLayout) gridWidth() int {
	return l.banks*l.bankWidth() + (l.banks-1)*kanaButtonGap
}

func (l kanaButtonsLayout) bodyWidth() int {
	return l.gridWidth() + kanaButtonGap + dotKanaWidth*l.dotCellWidth
}

func (m model) kanaButtonsFit() bool { return m.width >= 40 && m.height >= 18 }

func (m model) kanaButtonsLayout() kanaButtonsLayout {
	rows := len(m.rows())
	layout := kanaButtonsLayout{
		banks: 1, rowsPerBank: rows, columnStep: kanaButtonWidth, rowStep: 1,
		buttonHeight: 1, dotCellWidth: 1,
	}
	boxed := layout
	boxed.banks, boxed.rowsPerBank = 2, (rows+1)/2
	boxed.rowStep, boxed.buttonHeight = 3, 3
	if m.width >= boxed.bodyWidth() {
		layout = boxed
	}
	if m.width >= layout.bodyWidth()+dotKanaWidth {
		layout.dotCellWidth = 2
	}
	if m.width >= layout.bodyWidth()+layout.banks*(kanaButtonColumns-1) {
		layout.columnStep++
	}
	if m.height >= 22 {
		layout.rowStep++
	}
	layout.gridHeight = (layout.rowsPerBank-1)*layout.rowStep + layout.buttonHeight
	layout.bodyHeight = max(layout.gridHeight, len(dotKanaPatterns['あ'])+1)
	return layout
}

func (l kanaButtonsLayout) buttonPosition(row, column int) (x, y int) {
	bank := row / l.rowsPerBank
	return bank*(l.bankWidth()+kanaButtonGap) + column*l.columnStep, (row % l.rowsPerBank) * l.rowStep
}

func (m *model) clickKanaButton(x, y int) {
	if !m.kanaButtonsFit() {
		return
	}
	layout := m.kanaButtonsLayout()
	// The centered body sits below the title and above two lines of controls.
	x -= (m.width - layout.bodyWidth()) / 2
	y -= (m.height-layout.bodyHeight-3)/2 + 1 + (layout.bodyHeight-layout.gridHeight)/2
	for row, chars := range m.rows() {
		for column, char := range []rune(chars) {
			left, top := layout.buttonPosition(row, column)
			if x >= left && x < left+kanaButtonWidth && y >= top && y < top+layout.buttonHeight {
				m.kanaButtons = kanaButtonsState{row: row, column: column, pressed: char}
				return
			}
		}
	}
}

func (m *model) kanaButtonKey(key string) {
	if !m.kanaButtonsFit() {
		return
	}
	rows := m.rows()
	state := &m.kanaButtons
	layout := m.kanaButtonsLayout()
	bankStart := state.row / layout.rowsPerBank * layout.rowsPerBank
	bankEnd := min(bankStart+layout.rowsPerBank, len(rows)) - 1
	switch key {
	case "up":
		state.row = max(bankStart, state.row-1)
	case "down":
		state.row = min(bankEnd, state.row+1)
	case "left":
		if state.column > 0 {
			state.column--
		} else if bankStart > 0 {
			state.row -= layout.rowsPerBank
			state.column = utf8.RuneCountInString(rows[state.row]) - 1
		}
	case "right":
		if state.column+1 < utf8.RuneCountInString(rows[state.row]) {
			state.column++
		} else if state.row+layout.rowsPerBank < len(rows) {
			state.row += layout.rowsPerBank
			state.column = 0
		}
	case "enter", "space", " ":
		state.pressed = []rune(rows[state.row])[state.column]
	}
	state.column = min(state.column, utf8.RuneCountInString(rows[state.row])-1)
}

func kanaButtonLabel(char rune, boxed, focused, pressed bool) string {
	label := string(char)
	rim := lipgloss.Color("#6A9CB5")
	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E1F4FF")).
		Background(lipgloss.Color("#283848"))
	border, left, right := lipgloss.RoundedBorder(), "[", "]"
	if focused {
		rim = lipgloss.Color("#F8E56B")
		border, left, right = lipgloss.ThickBorder(), ">", "<"
	}
	if pressed {
		style = style.Foreground(lipgloss.Color("#20172E")).Background(lipgloss.Color("#F8E56B"))
		rim = lipgloss.Color("#F8E56B")
		border, left, right = lipgloss.NormalBorder(), "{", "}"
	}
	if boxed {
		return style.Border(border).BorderForeground(rim).Render(label)
	}
	return style.Render(left + label + right)
}

func (m model) kanaButtonsView() string {
	layout := m.kanaButtonsLayout()
	gridLines := make([]string, layout.gridHeight)
	for row, chars := range m.rows() {
		for column, char := range []rune(chars) {
			focused := row == m.kanaButtons.row && column == m.kanaButtons.column
			label := kanaButtonLabel(char, layout.buttonHeight > 1, focused, char == m.kanaButtons.pressed)
			x, y := layout.buttonPosition(row, column)
			for i, segment := range strings.Split(label, "\n") {
				line := gridLines[y+i]
				gridLines[y+i] = line + strings.Repeat(" ", x-ansi.StringWidth(line)) + segment
			}
		}
	}
	grid := lipgloss.Place(layout.gridWidth()+kanaButtonGap, layout.bodyHeight,
		lipgloss.Left, lipgloss.Center, strings.Join(gridLines, "\n"))

	accent := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F8E56B"))
	preview := "もじを おしてね"
	if char := m.kanaButtons.pressed; char != 0 {
		pattern := dotKanaPatterns[char]
		lines := make([]string, 0, len(pattern)+1)
		for _, dots := range pattern {
			lines = append(lines, accent.Render(dotKanaLine(dots, layout.dotCellWidth)))
		}
		lines = append(lines, lipgloss.PlaceHorizontal(dotKanaWidth*layout.dotCellWidth, lipgloss.Center,
			accent.Render("「"+string(char)+"」")))
		preview = strings.Join(lines, "\n")
	}
	preview = lipgloss.Place(dotKanaWidth*layout.dotCellWidth, layout.bodyHeight,
		lipgloss.Center, lipgloss.Center, preview)
	body := lipgloss.JoinHorizontal(lipgloss.Top, grid, preview)
	title := m.currentMenuItems()[int(ScreenKanaButtons)-1]
	content := lipgloss.JoinVertical(lipgloss.Center, accent.Render(title), body,
		"クリック / ↑↓←→ と Enter", "Esc: メニューへ")
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}
