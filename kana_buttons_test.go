package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestKanaButtonsClickRenderedKeys(t *testing.T) {
	for _, size := range [][2]int{{40, 18}, {62, 18}, {80, 24}, {89, 25}} {
		for _, kanaMode := range []bool{false, true} {
			m := initialModel()
			m.katakanaMode = kanaMode
			next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m = press(next.(model), '8', "8")
			if m.screen != ScreenKanaButtons || m.View().MouseMode != tea.MouseModeCellMotion {
				t.Fatal("8 must open the kana buttons with mouse support")
			}

			view := strings.Split(ansi.Strip(m.View().Content), "\n")
			for _, char := range m.kana() {
				found := false
				for y, line := range view {
					for _, frame := range [][2]string{{"[", "]"}, {">", "<"}, {"│", "│"}, {"┃", "┃"}} {
						if offset := strings.Index(line, frame[0]+string(char)+frame[1]); offset >= 0 {
							x := ansi.StringWidth(line[:offset]) + 1
							// A framed button also responds when its upper edge is clicked.
							if frame[0] == "│" || frame[0] == "┃" {
								y--
							}
							next, _ = m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
							m = next.(model)
							found = true
							break
						}
					}
					if found {
						break
					}
				}
				content := ansi.Strip(m.View().Content)
				if !found || !strings.Contains(content, "「"+string(char)+"」") || !strings.Contains(content, "█") {
					t.Fatalf("%dx%d: clicking %q must display its large glyph", size[0], size[1], char)
				}
			}
		}
	}
}

func TestKanaButtonsKeyboard(t *testing.T) {
	m := press(initialModel(), '8', "8")
	m = press(m, tea.KeyRight, "")
	m = press(m, tea.KeyDown, "")
	m = press(m, tea.KeyEnter, "")
	if !strings.Contains(ansi.Strip(m.View().Content), "「き」") {
		t.Fatal("moving right and down from あ then pressing Enter must show き")
	}
	for range 4 {
		m = press(m, tea.KeyRight, "")
	}
	m = press(m, tea.KeyEnter, "")
	if !strings.Contains(ansi.Strip(m.View().Content), "「ま」") {
		t.Fatal("moving right past こ must reach the adjacent bank at ま")
	}
	m = press(m, tea.KeyEsc, "")
	m = press(m, tea.KeyEnter, "")
	if m.kanaButtons.pressed != 0 {
		t.Fatal("reopening the game must start with an empty preview")
	}
}
