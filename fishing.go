package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type fishingState struct {
	choices  [10]rune
	target   rune
	selected int
	caught   bool
	message  string
	bucket   []rune
	liftTick int
}

const fishingLiftTicks = 12
const fishingFishWidth = 12
const fishingColumns = 5
const fishingMinWidth = fishingColumns * (fishingFishWidth + 1)

func (m model) fishingFits() bool { return m.width >= fishingMinWidth && m.height >= 18 }

func (m *model) newFishingRound() {
	kana := m.kana()
	// The bucket is the completed prefix of the kana list. Only the choice
	// positions and distractors are random; the target always follows kana order.
	targetIndex := len(m.fishing.bucket)
	m.fishing.target = kana[targetIndex]
	order := rand.Perm(len(kana) - 1)
	m.fishing.choices[0] = m.fishing.target
	for i := 1; i < len(m.fishing.choices); i++ {
		index := order[i-1]
		if index >= targetIndex {
			index++
		}
		m.fishing.choices[i] = kana[index]
	}
	rand.Shuffle(len(m.fishing.choices), func(i, j int) {
		m.fishing.choices[i], m.fishing.choices[j] = m.fishing.choices[j], m.fishing.choices[i]
	})
	m.fishing.selected = 0
	m.fishing.caught = false
	m.fishing.liftTick = 0
	m.fishing.message = "おなじ もじの さかなを えらんでね"
}

func (m *model) catchFish(index int) {
	if !m.fishingFits() || m.fishing.caught || index < 0 || index >= len(m.fishing.choices) {
		return
	}
	m.fishing.selected = index
	char := m.fishing.choices[index]
	if char != m.fishing.target {
		m.fishing.message = "それは「" + string(char) + "」！ もういちど！"
		return
	}
	m.fishing.caught = true
	m.fishing.bucket = append(m.fishing.bucket, char)
	m.fishing.message = "「" + string(char) + "」が つれたよ！"
	if len(m.fishing.bucket) == len(m.kana()) {
		m.fishing.message = "ぜんぶ つれた！ つりめいじん！"
	}
}

func (m *model) advanceFishing() {
	if !m.fishing.caught {
		return
	}
	if len(m.fishing.bucket) == len(m.kana()) {
		m.fishing.bucket = nil
	}
	m.newFishingRound()
}

func (m *model) fishingKey(key string) {
	if !m.fishingFits() {
		return
	}
	if m.fishing.caught {
		if key == "enter" || key == "space" || key == " " {
			m.advanceFishing()
		}
		return
	}
	switch key {
	case "left":
		m.fishing.selected = m.fishing.selected/fishingColumns*fishingColumns + (m.fishing.selected+fishingColumns-1)%fishingColumns
	case "right":
		m.fishing.selected = m.fishing.selected/fishingColumns*fishingColumns + (m.fishing.selected+1)%fishingColumns
	case "up", "down":
		m.fishing.selected = (m.fishing.selected + fishingColumns) % len(m.fishing.choices)
	case "enter", "space", " ":
		m.catchFish(m.fishing.selected)
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		m.catchFish(int(key[0] - '1'))
	case "0":
		m.catchFish(9)
	}
}

// Rendering and hit testing share terminal-cell coordinates, including after resize.
func (m model) fishingLayout() (left, top, width int) {
	width = min(80, m.width)
	return (m.width - width) / 2, (m.height - m.fishingSceneHeight()) / 2, width
}

func (m model) fishingSceneHeight() int { return min(20, m.height) }

func (m model) fishPosition(index int) (x, y int) {
	left, top, width := m.fishingLayout()
	slotWidth := width / fishingColumns
	rowGap := 3 + (m.fishingSceneHeight()-18)/2
	depth := 7 + index/fishingColumns*rowGap
	y = top + depth
	if m.fishing.caught && index == m.fishing.selected {
		y -= (depth - 4) * m.fishing.liftTick / fishingLiftTicks
	}
	return left + index%fishingColumns*slotWidth + (slotWidth-fishingFishWidth)/2, y
}

func fishLabel(char rune) string {
	return fmt.Sprintf(" ><( %c o )>", char)
}

func fishSprite(char rune) []string {
	return []string{"    .-^--.  ", fishLabel(char), "    '-v--'  "}
}

func (m model) fishingNextLabel() string {
	if len(m.fishing.bucket) == len(m.kana()) {
		return "[ はじめから あそぶ ]"
	}
	return "[ つぎは「" + string(m.kana()[len(m.fishing.bucket)]) + "」 ]"
}

func (m *model) fishingClick(x, y int) {
	if !m.fishingFits() {
		return
	}
	left, top, width := m.fishingLayout()
	if m.fishing.caught {
		label := m.fishingNextLabel()
		start := left + (width-ansi.StringWidth(label))/2
		if y == top+m.fishingSceneHeight()-2 && x >= start && x < start+ansi.StringWidth(label) {
			m.advanceFishing()
		}
		return
	}
	for i := range m.fishing.choices {
		fx, fy := m.fishPosition(i)
		if x >= fx && x < fx+fishingFishWidth && y >= fy && y < fy+3 {
			m.catchFish(i)
			return
		}
	}
}

func (m model) fishingView() string {
	left, top, width := m.fishingLayout()
	height := m.fishingSceneHeight()
	lines := make([]string, m.height)
	put := func(row int, text string) {
		lines[top+row] = strings.Repeat(" ", left+max(0, (width-ansi.StringWidth(text))/2)) + text
	}
	// Fish stay still while choosing. Only a successful catch animates briefly.
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("#72DDF7")).Bold(true)
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#8A958F"))
	water := lipgloss.NewStyle().Foreground(lipgloss.Color("#638BA5"))
	rod := lipgloss.NewStyle().Foreground(lipgloss.Color("#D4B483"))
	// Draw by terminal cells so sprites, water and the fishing line can overlap.
	draw := func(x, y int, text string) {
		line := lipgloss.NewStyle().Width(m.width).Render(lines[y])
		lines[y] = ansi.Cut(line, 0, x) + text + ansi.Cut(line, x+ansi.StringWidth(text), m.width)
	}
	put(0, m.currentMenuItems()[int(ScreenFishing)-1])
	put(1, muted.Render(fmt.Sprintf("%s → %s   つれた  %d / %d", string(m.kana()[0]), string(m.kana()[len(m.kana())-1]), len(m.fishing.bucket), len(m.kana()))))
	put(2, accent.Render("【 "+string(m.fishing.target)+" 】を つってね"))
	put(6, water.Render(strings.Repeat("~", width)))
	// Paint the selected fish last so its lift remains visible across both rows.
	for offset := 1; offset <= len(m.fishing.choices); offset++ {
		i := (m.fishing.selected + offset) % len(m.fishing.choices)
		char := m.fishing.choices[i]
		x, y := m.fishPosition(i)
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#B0C5CF"))
		// Use 0 on the tenth fish to match its one-key keyboard shortcut.
		key := (i + 1) % 10
		label := fmt.Sprintf(" %d ", key)
		if m.fishing.caught && i == m.fishing.selected {
			style = accent
			label = fmt.Sprintf("✓%d ", key)
		} else if m.fishing.caught {
			style = muted
		} else if i == m.fishing.selected {
			style = accent
			label = fmt.Sprintf("▶%d ", key)
		}
		sprite := fishSprite(char)
		sprite[0] = label + sprite[0][3:]
		for row, line := range sprite {
			draw(x, y+row, style.Render(line))
		}
	}
	// The rod points at the selected fish; a hook joins its mouth when caught.
	fx, fy := m.fishPosition(m.fishing.selected)
	hookX := fx + fishingFishWidth
	draw(left+1, top+3, rod.Render("╱"+strings.Repeat("─", hookX-left-2)+"┐"))
	hookY := fy - 1
	if m.fishing.caught {
		hookY = fy + 1
	}
	for y := top + 4; y < hookY; y++ {
		draw(hookX, y, rod.Render("│"))
	}
	draw(hookX, hookY, rod.Render("J"))
	put(height-5, m.fishing.message)
	// Show only the latest five catches so the full 46-letter game fits small terminals.
	bucket := m.fishing.bucket[max(0, len(m.fishing.bucket)-5):]
	if len(bucket) > 0 {
		chars := make([]string, len(bucket))
		for i, char := range bucket {
			chars[i] = string(char)
		}
		put(height-4, muted.Render("バケツ [ "+strings.Join(chars, " ")+" ]"))
	} else {
		put(height-4, muted.Render("バケツ [ まだ からっぽ ]"))
	}
	if m.fishing.caught {
		put(height-2, accent.Render(m.fishingNextLabel()))
		put(height-1, muted.Render("クリック / Space で つぎへ  Esc もどる"))
	} else {
		put(height-2, "クリック / 1〜9・0 で つる（0は10ひきめ）")
		put(height-1, muted.Render("矢印 えらぶ  Enter つる  Esc もどる"))
	}
	return fit(strings.Join(lines, "\n"), m.width, m.height)
}
