package main

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestIceCrossing(t *testing.T) {
	for _, katakana := range []bool{false, true} {
		m := initialModel()
		m.width, m.height = 40, 18
		m.katakanaMode = katakana
		m = press(m, '9', "9")
		if m.screen != ScreenIce || m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal("menu 9 must open the clickable ice game")
		}
		for step, target := range m.kana() {
			s := m.ice
			chosen := -1
			wrong := -1
			seen := map[rune]bool{}
			for i, char := range s.choices {
				if i == s.standing {
					continue
				}
				if seen[char] || !slices.Contains(m.kana(), char) {
					t.Fatal("invalid choice")
				}
				seen[char] = true
				if char == target {
					chosen = i
				} else {
					wrong = i
				}
			}
			if chosen < 0 || wrong < 0 {
				t.Fatal("invalid round")
			}
			key := rune('1' + wrong)
			m = press(m, key, string(key))
			if !m.ice.retry || m.ice.landed != step || m.ice.jumpFrame != 0 {
				t.Fatal("a missed jump should be retryable")
			}
			view := strings.Split(ansi.Strip(m.View().Content), "\n")
			// Click the matching letter at its rendered location.
			for y, line := range view {
				if offset := strings.Index(line, "╱  "+string(target)+"  ╲"); offset >= 0 {
					x := ansi.StringWidth(line[:offset]) + 3
					next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
					m = next.(model)
					break
				}
			}
			if m.ice.jumpFrame != 1 {
				t.Fatal("click did not start the jump")
			}
			m = press(m, tea.KeyRight, "")
			for range iceJumpFrames {
				next, _ := m.Update(tickMsg{})
				m = next.(model)
			}
			if m.ice.landed != step+1 || m.ice.standing != chosen || m.ice.choices[chosen] != target {
				t.Fatal("incorrect landing")
			}
		}
		if !strings.Contains(ansi.Strip(m.View().Content), "ゴール") {
			t.Fatal("missing finish")
		}
		m = press(m, tea.KeyEnter, "")
		if m.ice.landed != 0 || m.screen != ScreenIce {
			t.Fatal("replay did not reset round")
		}
	}
}
