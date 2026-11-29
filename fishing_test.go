package main

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestFishingRounds(t *testing.T) {
	for _, katakanaMode := range []bool{false, true} {
		m := initialModel()
		m.katakanaMode = katakanaMode
		m = press(m, '7', "7")
		if m.screen != ScreenFishing || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("7 must open fishing with mouse input")
		}
		for round, want := range m.kana() {
			if m.fishing.target != want {
				t.Fatalf("round %d: target = %c, want %c", round, m.fishing.target, want)
			}
			correct := slices.Index(m.fishing.choices[:], m.fishing.target)
			if correct < 0 || m.fishing.caught {
				t.Fatal("new round must have a catchable target")
			}
			for i, char := range m.fishing.choices {
				if !slices.Contains(m.kana(), char) || slices.Contains(m.fishing.choices[:i], char) {
					t.Fatal("choices must be unique and belong to the active kana mode")
				}
			}
			wrong := correct/5*5 + (correct+1)%5
			m = press(m, rune('0'+(wrong+1)%10), string(rune('0'+(wrong+1)%10)))
			if m.fishing.caught || len(m.fishing.bucket) != round || !strings.Contains(m.fishing.message, "もういちど") {
				t.Fatal("wrong answers must allow another attempt without adding fish")
			}
			// Selection wraps and Enter catches the selected fish.
			m = press(m, tea.KeyLeft, "")
			if m.fishing.selected != correct {
				t.Fatal("left must wrap within the current row")
			}
			m = press(m, tea.KeyEnter, "")
			if !m.fishing.caught || len(m.fishing.bucket) != round+1 || m.fishing.bucket[round] != m.fishing.target {
				t.Fatal("correct choice must add its kana to the bucket")
			}
			m = press(m, '1', "1")
			if len(m.fishing.bucket) != round+1 {
				t.Fatal("repeated catches must not add duplicate rewards")
			}
			if !slices.Equal(m.fishing.bucket, m.kana()[:round+1]) {
				t.Fatal("the bucket must contain every caught kana in order")
			}
			m.width, m.height = 65, 18
			view := ansi.Strip(m.View().Content)
			assertFits(t, m.View().Content, 65, 18)
			if !strings.Contains(view, m.fishingNextLabel()) || !strings.Contains(view, "Esc") {
				t.Fatal("progress and next controls must remain visible through the last round")
			}
			if round == len(m.kana())-1 && !strings.Contains(ansi.Strip(m.View().Content), "つりめいじん") {
				t.Fatal("the final kana must show the finish message")
			}
			m = press(m, tea.KeySpace, " ")
		}
		if len(m.fishing.bucket) != 0 || m.fishing.caught || m.fishing.target != m.kana()[0] {
			t.Fatal("playing again must start with an empty bucket")
		}
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu || m.View().MouseMode == tea.MouseModeCellMotion {
			t.Fatal("Esc must leave fishing and disable mouse tracking")
		}
	}
}

func TestFishingMouseAndResize(t *testing.T) {
	for _, size := range [][2]int{{65, 18}, {80, 24}, {120, 40}} {
		for correct := 0; correct < 10; correct++ {
			m := initialModel()
			m.openScreen(ScreenFishing)
			next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m = next.(model)
			// Exercise every visible choice position, regardless of shuffle.
			m.fishing.target = m.fishing.choices[correct]
			x, y := m.fishPosition(correct)
			lines := strings.Split(ansi.Strip(m.View().Content), "\n")
			if !strings.Contains(ansi.Cut(lines[y+1], x, m.width), fishLabel(m.fishing.target)) {
				t.Fatal("click coordinates must match the rendered fish after resize")
			}
			for _, button := range []tea.MouseButton{tea.MouseRight, tea.MouseLeft} {
				next, _ = m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: button})
				m = next.(model)
				if m.fishing.caught {
					t.Fatal("clicks outside fish must be ignored")
				}
			}
			next, _ = m.Update(tea.MouseClickMsg{X: x + 6, Y: y, Button: tea.MouseLeft})
			m = next.(model)
			if !m.fishing.caught || len(m.fishing.bucket) != 1 {
				t.Fatal("clicking the target fish must catch it")
			}
			assertFits(t, m.View().Content, size[0], size[1])
			left, top, width := m.fishingLayout()
			next, _ = m.Update(tea.MouseClickMsg{X: left + width/2, Y: top + m.fishingSceneHeight() - 2, Button: tea.MouseLeft})
			m = next.(model)
			if m.fishing.caught || len(m.fishing.bucket) != 1 {
				t.Fatal("the next button must advance and keep the bucket")
			}
		}
	}
}

func TestFishingStableDisplayAndSmallScreen(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenFishing)
	for _, caught := range []bool{false, true} {
		if caught {
			m.catchFish(slices.Index(m.fishing.choices[:], m.fishing.target))
			for i := 0; i < fishingLiftTicks; i++ {
				next, _ := m.Update(tickMsg{})
				m = next.(model)
			}
		}
		before := m.View().Content
		for i := 0; i < 80; i++ {
			next, cmd := m.Update(tickMsg{})
			m = next.(model)
			if cmd == nil || m.View().Content != before {
				t.Fatal("timer must continue without moving or recoloring the fishing screen")
			}
		}
	}
	m.openScreen(ScreenFishing)
	m.width, m.height = 20, 8
	correct := slices.Index(m.fishing.choices[:], m.fishing.target)
	m = press(m, rune('1'+correct), string(rune('1'+correct)))
	m.fishingClick(1, 1)
	if m.fishing.caught || m.View().MouseMode == tea.MouseModeCellMotion {
		t.Fatal("hidden fish must not accept input on a small terminal")
	}
	for _, dots := range []bool{false, true} {
		m = initialModel()
		m.width, m.height, m.dotMode = 40, 18, dots
		view := ansi.Strip(m.View().Content)
		if !strings.Contains(view, "7  ひらがなつり") || !strings.Contains(view, "q: おわり") {
			t.Fatal("the seven-item menu and controls must fit at the minimum size")
		}
	}
}

func TestFishingLiftAndSpriteHitArea(t *testing.T) {
	for _, size := range [][2]int{{65, 18}, {80, 24}, {120, 40}} {
		for choice := 0; choice < 10; choice++ {
			for row := 0; row < 3; row++ {
				m := initialModel()
				m.width, m.height = size[0], size[1]
				m.openScreen(ScreenFishing)
				correct := slices.Index(m.fishing.choices[:], m.fishing.target)
				m.fishing.choices[choice], m.fishing.choices[correct] = m.fishing.choices[correct], m.fishing.choices[choice]
				x, y := m.fishPosition(choice)
				next, _ := m.Update(tea.MouseClickMsg{X: x + 6, Y: y + row, Button: tea.MouseLeft})
				m = next.(model)
				if !m.fishing.caught || m.fishing.selected != choice {
					t.Fatal("body, fins and number must all catch the selected fish")
				}
				before := m.View().Content
				for tick := 0; tick < fishingLiftTicks; tick++ {
					next, _ = m.Update(tickMsg{})
					m = next.(model)
					assertFits(t, m.View().Content, size[0], size[1])
				}
				_, liftedY := m.fishPosition(choice)
				_, top, _ := m.fishingLayout()
				if liftedY+1 >= top+6 || m.View().Content == before || len(m.fishing.bucket) != 1 {
					t.Fatal("the catch must lift above the water and award exactly one fish")
				}
				for _, line := range fishSprite(m.fishing.target) {
					if ansi.StringWidth(line) != fishingFishWidth {
						t.Fatal("all fish rows must fit their shared hit area")
					}
				}
				m = press(m, tea.KeySpace, " ")
				if m.fishing.liftTick != 0 || m.fishing.caught || m.fishing.target != 'い' {
					t.Fatal("advancing must reset the animation and retain kana order")
				}
			}
		}
	}
}

func TestFishingTenFishNavigation(t *testing.T) {
	for choice := 0; choice < 10; choice++ {
		m := initialModel()
		m.openScreen(ScreenFishing)
		m.fishing.selected = choice
		m = press(m, tea.KeyDown, "")
		if m.fishing.selected != (choice+5)%10 {
			t.Fatal("down must move to the other row in the same column")
		}
		m = press(m, tea.KeyUp, "")
		if m.fishing.selected != choice {
			t.Fatal("up must restore the original row")
		}
		m = press(m, tea.KeyRight, "")
		if m.fishing.selected != choice/5*5+(choice+1)%5 {
			t.Fatal("right must move within the current row")
		}
		m.fishing.target = m.fishing.choices[choice]
		key := rune('0' + (choice+1)%10)
		m = press(m, key, string(key))
		if !m.fishing.caught || m.fishing.selected != choice {
			t.Fatal("each of the ten number keys must catch its corresponding fish")
		}
	}
}

func TestFishingResizeNoticeKeepsRound(t *testing.T) {
	for _, size := range [][2]int{{40, 18}, {64, 24}, {65, 17}} {
		m := initialModel()
		m.openScreen(ScreenFishing)
		correct := slices.Index(m.fishing.choices[:], m.fishing.target)
		m.fishing.choices[correct], m.fishing.choices[9] = m.fishing.choices[9], m.fishing.choices[correct]
		choices := m.fishing.choices
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m = next.(model)
		view := m.View()
		if view.MouseMode == tea.MouseModeCellMotion || !strings.Contains(ansi.Strip(view.Content), "65列 × 18行") {
			t.Fatal("a small fishing window must show its specific size requirement without mouse input")
		}
		m = press(m, '0', "0")
		m.catchFish(9)
		m.fishingClick(1, 1)
		if m.fishing.caught || len(m.fishing.bucket) != 0 {
			t.Fatal("hidden fish must not accept keyboard or mouse catches")
		}
		next, _ = m.Update(tea.WindowSizeMsg{Width: 65, Height: 18})
		m = next.(model)
		if m.fishing.choices != choices || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("enlarging the window must restore the same round")
		}
		m = press(m, '0', "0")
		if !m.fishing.caught || m.fishing.bucket[0] != 'あ' {
			t.Fatal("0 must catch the tenth fish after enlarging the window")
		}
	}
}
