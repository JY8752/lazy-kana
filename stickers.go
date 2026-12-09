package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	stickerWidth     = 6
	stickerStride    = stickerWidth + 1
	stickerPageWidth = 5 * stickerStride
	stickerReplay    = "[ もういちど ]"
)

func (m *model) stickerCount() *int {
	if m.katakanaMode {
		return &m.stickerAlbums.katakana
	}
	return &m.stickerAlbums.hiragana
}

func (m model) stickersFit() bool { return m.width >= 40 && m.height >= 18 }

type stickerLayout struct{ pages, rows, strideY, stickerHeight, left, top int }

func (m model) stickerLayout() stickerLayout {
	pages := 1
	if m.width >= 2*stickerPageWidth+7 {
		pages = 2
	}
	rows := len(m.rows()) / pages
	height := 1
	if m.height >= 7+3*rows {
		height = 3
	}
	stride := min(height+1, (m.height-7-height)/(rows-1))
	gridHeight := (rows-1)*stride + height
	width := pages*(stickerPageWidth+3) + 1
	return stickerLayout{pages, rows, stride, height, (m.width - width) / 2, (m.height - gridHeight - 7) / 2}
}

func (l stickerLayout) gridHeight() int { return (l.rows-1)*l.strideY + l.stickerHeight }

func (m *model) stickerClick(x, y int) {
	if !m.stickersFit() {
		return
	}
	l := m.stickerLayout()
	count := m.stickerCount()
	if *count == len(m.kana()) {
		w := lipgloss.Width(stickerReplay)
		start := (m.width - w) / 2
		if y == l.top+l.gridHeight()+5 && x >= start && x < start+w {
			*count = 0
		}
		return
	}
	index := 0
	for row, chars := range m.rows() {
		for col := range []rune(chars) {
			if index == *count {
				left := l.left + 2 + (row/l.rows)*(stickerPageWidth+3) + col*stickerStride
				top := l.top + 3 + (row%l.rows)*l.strideY
				if y >= top && y < top+l.stickerHeight && x >= left && x < left+stickerWidth {
					(*count)++
				}
				return
			}
			index++
		}
	}
}

func (m *model) stickerKey(key string) {
	if !m.stickersFit() {
		return
	}
	count := m.stickerCount()
	switch key {
	case "enter", "space", " ":
		if *count < len(m.kana()) {
			(*count)++
		}
	case "r", "R":
		if *count == len(m.kana()) {
			*count = 0
		}
	}
}

func (m model) stickerView() string {
	l := m.stickerLayout()
	count := *m.stickerCount()
	kana := m.kana()
	paper := lipgloss.NewStyle().Background(lipgloss.Color("#F5EDDC")).Foreground(lipgloss.Color("#73665A"))
	ink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFE8B6")).Bold(true)
	edge := lipgloss.NewStyle().Foreground(lipgloss.Color("#DEBC94"))
	lines := make([]string, m.height)
	center := func(row int, s string) { lines[l.top+row] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, s) }
	center(0, ink.Render(m.currentMenuItems()[int(ScreenStickers)-1]))
	center(1, fmt.Sprintf("%d / %d まい", count, len(kana)))
	rule := strings.Repeat("─", stickerPageWidth+2)
	bookLine := func(row int, s string) { lines[l.top+row] = strings.Repeat(" ", l.left) + s }
	bookLine(2, edge.Render("╭"+strings.Join(repeatPages(rule, l.pages), "┬")+"╮"))
	pageRows := make([]string, len(m.rows())*l.stickerHeight)
	index := 0
	for row, chars := range m.rows() {
		for _, ch := range chars {
			sticker := roundSticker(paper, ch, row, index, count, l.stickerHeight)
			for dy, line := range sticker {
				pageRows[row*l.stickerHeight+dy] += line + paper.Render(" ")
			}
			index++
		}
	}
	for i, line := range pageRows {
		pageRows[i] += paper.Render(strings.Repeat(" ", stickerPageWidth-lipgloss.Width(line)))
	}
	for y := 0; y < l.gridHeight(); y++ {
		pages := repeatPages(paper.Render(strings.Repeat(" ", stickerPageWidth)), l.pages)
		if dy := y % l.strideY; dy < l.stickerHeight {
			for i := range pages {
				row := i*l.rows + y/l.strideY
				pages[i] = pageRows[row*l.stickerHeight+dy]
			}
		}
		bookLine(3+y, paper.Render("│ ")+strings.Join(pages, paper.Render(" ║ "))+paper.Render(" │"))
	}
	end := l.gridHeight() + 3
	bookLine(end, edge.Render("╰"+strings.Join(repeatPages(rule, l.pages), "┴")+"╯"))
	if count > 0 {
		center(end+1, ink.Render(fmt.Sprintf("「%c」を ぺたっ！", kana[count-1])))
	}
	if count == len(kana) {
		center(end+1, ink.Render("★ ぜんぶ はれたよ！ ★"))
		center(end+2, stickerReplay)
		center(end+3, "R もういちど   Esc もどる")
	} else {
		center(end+2, fmt.Sprintf("「%c」の わくに シールを はろう", kana[count]))
		center(end+3, "クリック / Enter はる   Esc もどる")
	}
	return strings.Join(lines, "\n")
}

// The lower edge reverses ink and paper to mirror the upper block shapes.
func roundSticker(paper lipgloss.Style, ch rune, row, index, count, height int) []string {
	if index < count {
		color := lipgloss.Color(palette[row%len(palette)])
		rim := paper.Foreground(color)
		face := paper.Bold(true).Foreground(lipgloss.Color("#241D35")).Background(color)
		if height == 1 {
			return []string{paper.Render(" ") + rim.Render("◖") + face.Render(string(ch)) + rim.Render("◗") + paper.Render(" ")}
		}
		return []string{
			rim.Render("▂▆▇▇▆▂"),
			rim.Render("██") + face.Render(string(ch)) + rim.Render("██"),
			rim.Reverse(true).Render("▆▂▁▁▂▆"),
		}
	}

	outline := paper.Foreground(lipgloss.Color("#B5A999"))
	label := "❨ " + string(ch) + " ❩"
	if index == count {
		outline = paper.Bold(true).Foreground(lipgloss.Color("#80354A"))
		label = "( " + string(ch) + " )"
	}
	if height == 1 {
		return []string{outline.Render(label)}
	}
	return []string{outline.Render("⢠⠖⠉⠉⠲⡄"), outline.Render(label), outline.Render("⠘⠦⣀⣀⠴⠃")}
}

func repeatPages(line string, pages int) []string {
	if pages == 2 {
		return []string{line, line}
	}
	return []string{line}
}
