package main

import (
	"math/bits"
	"math/rand/v2"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var tracePraiseMessages = []string{
	"✨ やったね！ ✨",
	"✨ すごいね！ ✨",
	"✨ じょうず！ ✨",
	"✨ できたね！ ✨",
	"✨ がんばったね！ ✨",
}

func (m model) traceOrigin() (int, int) {
	return max(0, (m.width-dotKanaWidth*2)/2), max(2, (m.height-14)/2)
}

func (m *model) changeTrace(step int) {
	if m.traceHistory == nil {
		m.traceHistory = make(map[int][14]uint32)
	}
	m.traceHistory[m.traceIndex] = m.traceMarks
	count := len(m.kana())
	m.traceIndex = (m.traceIndex + step + count) % count
	m.traceMarks = m.traceHistory[m.traceIndex]
	m.traceCount = 0
	for _, row := range m.traceMarks {
		m.traceCount += bits.OnesCount32(row)
	}
	m.traceDragging = false
}

func (m *model) tracePaint(x, y int) {
	if m.width < 40 || m.height < 18 {
		return
	}
	left, top := m.traceOrigin()
	col, row := (x-left)/2, y-top
	if x < left || col >= dotKanaWidth || row < 0 || row >= 14 {
		return
	}
	pattern := dotKanaPatterns[m.kana()[m.traceIndex]]
	// Nearby dots count too, so small hand movements still feel responsive.
	for _, offset := range [][2]int{{0, 0}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		cx, cy := col+offset[0], row+offset[1]
		if cx < 0 || cx >= dotKanaWidth || cy < 0 || cy >= 14 {
			continue
		}
		bit := uint32(1) << (dotKanaWidth - 1 - cx)
		if pattern[cy]&bit != 0 && m.traceMarks[cy]&bit == 0 {
			m.traceMarks[cy] |= bit
			m.traceCount++
			if m.traceMarks == pattern && m.tracePraise[m.traceIndex] == "" {
				if m.tracePraise == nil {
					m.tracePraise = make(map[int]string)
				}
				m.tracePraise[m.traceIndex] = tracePraiseMessages[rand.IntN(len(tracePraiseMessages))]
			}
			return
		}
	}
}

func (m model) traceView() string {
	left, top := m.traceOrigin()
	lines := make([]string, m.height)
	char := m.kana()[m.traceIndex]
	lines[top-2] = m.traceCenter(colorful("🖍  "+string(char)+" を なぞろう", m.color))
	pattern := dotKanaPatterns[char]
	faint := lipgloss.NewStyle().Foreground(lipgloss.Color("#687080"))
	for row, dots := range pattern {
		var line strings.Builder
		line.WriteString(strings.Repeat(" ", left))
		for col := 0; col < dotKanaWidth; col++ {
			bit := uint32(1) << (dotKanaWidth - 1 - col)
			switch {
			case m.traceMarks[row]&bit != 0:
				line.WriteString(lipgloss.NewStyle().Bold(true).
					Foreground(lipgloss.Color(palette[(m.color+row/2)%len(palette)])).Render("██"))
			case dots&bit != 0:
				line.WriteString(faint.Render("░░"))
			default:
				line.WriteString("  ")
			}
		}
		lines[top+row] = line.String()
	}
	status := "マウスで もじを なぞってね"
	if praise := m.tracePraise[m.traceIndex]; praise != "" {
		status = praise
	}
	lines[top+14] = m.traceCenter(colorful(status, m.color))
	lines[top+15] = m.traceCenter("← まえ   Space つぎ   Esc メニュー")
	return strings.Join(lines, "\n")
}

func (m model) traceCenter(s string) string {
	return strings.Repeat(" ", max(0, (m.width-ansi.StringWidth(s))/2)) + s
}
