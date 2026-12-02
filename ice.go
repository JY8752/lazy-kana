package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	iceJumpFrames  = 8
	iceSceneHeight = 18
	iceFloeWidth   = 8
	iceFloeY       = 10
	iceReplay      = "[ もういちど あそぶ ]"
)

type iceState struct {
	landed, standing, selected int
	jumpFrame                  int // zero while waiting for a choice
	choices                    [4]rune
	retry                      bool
}

func (m model) iceFits() bool { return m.width >= 40 && m.height >= iceSceneHeight }

// The occupied floe keeps its letter. Only the three open floes get a new deal.
func (m *model) dealIce() {
	s := &m.ice
	kana := m.kana()
	other := rand.Perm(len(kana) - 1)
	letters := []rune{kana[s.landed], kana[(s.landed+1+other[0])%len(kana)], kana[(s.landed+1+other[1])%len(kana)]}
	rand.Shuffle(len(letters), func(i, j int) { letters[i], letters[j] = letters[j], letters[i] })
	for i := range s.choices {
		if i != s.standing {
			s.choices[i], letters = letters[0], letters[1:]
		}
	}
	s.selected = (s.standing + 1) % len(s.choices)
	s.retry = false
}

func (m *model) chooseIce(i int) {
	s := &m.ice
	if s.jumpFrame != 0 || s.landed == len(m.kana()) || i == s.standing {
		return
	}
	s.selected = i
	s.retry = s.choices[i] != m.kana()[s.landed]
	if !s.retry {
		s.jumpFrame = 1
	}
}

func (m *model) tickIce() {
	s := &m.ice
	if s.jumpFrame == 0 || !m.iceFits() {
		return
	}
	if s.jumpFrame < iceJumpFrames {
		s.jumpFrame++
		return
	}
	s.standing = s.selected
	s.landed++
	s.jumpFrame = 0
	if s.landed < len(m.kana()) {
		m.dealIce()
	}
}

func (m *model) iceKey(key string) {
	s := &m.ice
	if !m.iceFits() || s.jumpFrame > 0 {
		return
	}
	if s.landed == len(m.kana()) {
		if key == "enter" || key == "space" || key == " " {
			m.openScreen(ScreenIce)
		}
		return
	}
	switch key {
	case "1", "2", "3", "4":
		m.chooseIce(int(key[0] - '1'))
	case "left", "right":
		step := 1
		if key == "left" {
			step = -1
		}
		n := len(s.choices)
		s.selected = (s.selected + step + n) % n
		if s.selected == s.standing {
			s.selected = (s.selected + step + n) % n
		}
		s.retry = false
	case "enter", "space", " ":
		m.chooseIce(s.selected)
	}
}

type iceLayout struct{ left, top, stride int }

func (m model) iceLayout() iceLayout {
	stride := min(16, m.width/len(m.ice.choices))
	return iceLayout{(m.width - stride*len(m.ice.choices)) / 2, (m.height - iceSceneHeight) / 2, stride}
}

func (l iceLayout) floeX(i int) int { return l.left + i*l.stride + (l.stride-iceFloeWidth)/2 }

func (m *model) iceClick(x, y int) {
	if !m.iceFits() {
		return
	}
	l := m.iceLayout()
	y -= l.top
	if m.ice.landed == len(m.kana()) {
		width := lipgloss.Width(iceReplay)
		left := (m.width - width) / 2
		if y == 16 && x >= left && x < left+width {
			m.openScreen(ScreenIce)
		}
		return
	}
	if y < iceFloeY || y > iceFloeY+3 {
		return
	}
	for i := range m.ice.choices {
		left := l.floeX(i)
		if x >= left && x < left+iceFloeWidth {
			m.chooseIce(i)
			return
		}
	}
}

func (m model) iceView() string {
	s, l := m.ice, m.iceLayout()
	frost := lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E9F4"))
	water := lipgloss.NewStyle().Foreground(lipgloss.Color("#539CBC"))
	gold := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD77A"))
	lines := make([]string, m.height)
	center := func(y int, line string) {
		lines[l.top+y] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, line)
	}
	center(0, frost.Bold(true).Render("❄  "+m.currentMenuItems()[int(ScreenIce)-1]+"  ❄"))
	center(1, fmt.Sprintf("%d / %d", s.landed, len(m.kana())))
	done := s.landed == len(m.kana())
	if done {
		center(3, gold.Render("ゴール！ ぜんぶ わたれたね！"))
	} else {
		center(3, gold.Render(fmt.Sprintf("「%c」の こおりへ！", m.kana()[s.landed])))
	}
	center(4, water.Render("✧       /╲            ✧     /╲   "))
	center(5, water.Render("    /╲ /  ╲    ·         /╲/  ╲  "))

	x := l.floeX(s.standing) + iceFloeWidth/2 - 1
	y := iceFloeY - 1
	if t := s.jumpFrame; t > 0 {
		x += (l.floeX(s.selected) - l.floeX(s.standing)) * t / iceJumpFrames
		y -= (12 * t * (iceJumpFrames - t)) / (iceJumpFrames * iceJumpFrames)
	}
	// Overlay the penguin on its own sky row; never hide a choice while jumping.
	lines[l.top+y] = strings.Repeat(" ", x) + "🐧"
	for i, char := range s.choices {
		label := "・"
		if char != 0 {
			label = string(char)
		}
		number := fmt.Sprintf("   %d    ", i+1)
		rim := frost
		if i == s.standing {
			number = "  ここ  "
		} else if i == s.selected {
			number = fmt.Sprintf("  ▶%d    ", i+1)
			rim = gold
		}
		face := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#B9EDF4")).Foreground(lipgloss.Color("#123D57"))
		floe := []string{rim.Render(" ╱▔▔▔▔╲ "), rim.Render("╱") + face.Render("  "+label+"  ") + rim.Render("╲"), water.Render("╲▁▁▁▁▁▁╱"), rim.Render(number)}
		for dy, segment := range floe {
			row := l.top + iceFloeY + dy
			lines[row] += strings.Repeat(" ", l.floeX(i)-lipgloss.Width(lines[row])) + segment
		}
	}
	center(14, water.Render("∼     ∼∼        ∼     ∼∼        ∼"))
	switch {
	case done:
		center(16, gold.Render(iceReplay))
	case s.jumpFrame > 0:
		center(16, gold.Render("ぴょーん！"))
	case s.retry:
		center(16, frost.Render("もういちど さがしてみよう"))
	default:
		center(16, "こおりを クリック / 1〜4")
	}
	center(17, "← → と Enter   Esc もどる")
	return strings.Join(lines, "\n")
}
