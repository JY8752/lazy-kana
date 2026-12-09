package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestStickerAlbums(t *testing.T) {
	m := press(initialModel(), '0', "0")
	if m.screen != ScreenStickers {
		t.Fatal("0 should open the sticker album")
	}
	m = press(m, tea.KeyEnter, "")
	m = press(m, tea.KeyEsc, "")
	m = press(m, 'k', "k")
	m = press(m, tea.KeyEnter, "")
	for i, ch := range katakana {
		// Change between the single page and spread during play.
		if i%2 == 0 {
			m.width, m.height = 40, 18
		} else {
			m.width, m.height = 81, 25
		}
		v := m.View()
		assertFits(t, v.Content, m.width, m.height)
		if v.MouseMode != tea.MouseModeCellMotion {
			t.Fatal("mouse not enabled")
		}
		if *m.stickerCount() != i {
			t.Fatal("wrong album progress")
		}
		label := "( " + string(ch) + " )"
		found := false
		for y, line := range strings.Split(ansi.Strip(v.Content), "\n") {
			pos := strings.Index(line, label)
			if pos < 0 {
				continue
			}
			x := ansi.StringWidth(line[:pos]) + 2
			if m.height == 25 {
				y-- // The curved top of the sticker is clickable too.
			}
			next, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			m = next.(model)
			next, _ = m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			m = next.(model)
			found = true
			break
		}
		if !found || *m.stickerCount() != i+1 {
			t.Fatalf("could not place just %c", ch)
		}
	}
	m = press(m, tea.KeyEnter, "")
	if !strings.Contains(ansi.Strip(m.View().Content), "ぜんぶ はれたよ") {
		t.Fatal("completed album must stay visible")
	}
	m = press(m, 'r', "r")
	if m.stickerAlbums.katakana != 0 || m.stickerAlbums.hiragana != 1 {
		t.Fatal("replay must reset only this album")
	}
	m = press(m, tea.KeyEsc, "")
	m = press(m, 'k', "k")
	m = press(m, '0', "0")
	if !strings.Contains(ansi.Strip(m.View().Content), "( い )") {
		t.Fatal("hiragana should resume at い")
	}
}
