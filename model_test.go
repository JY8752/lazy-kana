package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func press(m model, code rune, text string) model {
	next, _ := m.Update(tea.KeyPressMsg{Code: code, Text: text})
	return next.(model)
}

func TestGojuonCycle(t *testing.T) {
	m := initialModel()
	m = press(m, tea.KeyEnter, "")
	for _, want := range gojuon {
		if got := gojuon[m.kanaIndex]; got != want {
			t.Fatalf("got %c, want %c", got, want)
		}
		oldColor := m.color
		m = press(m, tea.KeySpace, " ")
		if m.color == oldColor {
			t.Fatal("Space must change the color")
		}
	}
	if m.kanaIndex != 0 {
		t.Fatal("gojuon did not wrap to あ")
	}
}

func TestDisplayMode(t *testing.T) {
	m := initialModel()
	if _, dotted := m.kanaDisplay("あ"); dotted {
		t.Fatal("normal card must be the default display mode")
	}
	m = press(m, 'd', "d")
	if !m.dotMode {
		t.Fatal("d must enable dot mode from the menu")
	}

	display, dotted := m.kanaDisplay("あ")
	if !dotted {
		t.Fatal("あ must use the large dot-art glyph on an 80x24 terminal")
	}
	plain := ansi.Strip(display)
	lines := strings.Split(plain, "\n")
	if len(lines) != 14 || strings.Count(plain, "█") < 100 {
		t.Fatalf("dot art is not large enough: %d lines, %d blocks", len(lines), strings.Count(plain, "█"))
	}
	for _, line := range lines {
		if ansi.StringWidth(line) != 36 {
			t.Fatalf("dot-art row width = %d, want 36", ansi.StringWidth(line))
		}
	}
	assertFits(t, m.View().Content, 80, 24)
	for index, char := range gojuon {
		display, dotted = m.kanaDisplay(string(char))
		if !dotted {
			t.Fatalf("%c is missing its dot-art glyph", char)
		}
		lines = strings.Split(ansi.Strip(display), "\n")
		if len(lines) != 14 {
			t.Fatalf("%c has %d rows, want 14", char, len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) != 36 {
				t.Fatalf("%c row width = %d, want 36", char, ansi.StringWidth(line))
			}
		}
		m.kanaIndex = index
		m.screen = ScreenGojuon
		assertFits(t, m.View().Content, 80, 24)
	}
	if len(dotKanaPatterns) != len(gojuon)+len(katakana) {
		t.Fatalf("dot font has %d glyphs, want %d", len(dotKanaPatterns), len(gojuon)+len(katakana))
	}

	m.width, m.height = 40, 18
	_, dotted = m.kanaDisplay("あ")
	if dotted {
		t.Fatal("small terminals must fall back to the compact kana card")
	}
	m.width, m.height = 44, 22
	if _, dotted = m.kanaDisplay("あ"); dotted {
		t.Fatal("a terminal shorter than the complete dot view must use the compact card")
	}

	m.width, m.height = 80, 24
	if _, dotted = m.kanaDisplay("が"); dotted {
		t.Fatal("unsupported name characters must use the compact kana card")
	}
	m = press(m, tea.KeyEsc, "")
	m = press(m, 'd', "d")
	if m.dotMode {
		t.Fatal("d must switch dot mode off")
	}
}

func TestDotSizeHint(t *testing.T) {
	for _, katakanaMode := range []bool{false, true} {
		for _, screen := range []Screen{ScreenMenu, ScreenGojuon, ScreenName, ScreenTrace} {
			for _, size := range [][2]int{{40, 18}, {43, 24}, {44, 22}, {44, 23}, {80, 24}, {30, 10}, {80, 17}} {
				t.Run(fmt.Sprintf("katakana=%t/screen=%d/%dx%d", katakanaMode, screen, size[0], size[1]), func(t *testing.T) {
					m := initialModel()
					m.katakanaMode = katakanaMode
					m.openScreen(screen)
					for _, dotMode := range []bool{false, true} {
						m.dotMode = dotMode
						next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
						m = next.(model)
						view := ansi.Strip(m.View().Content)
						wantHint := dotMode && (screen == ScreenMenu || screen == ScreenGojuon) && (size[0] < 44 || size[1] < 23)
						if strings.Contains(view, dotSizeHint) != wantHint {
							t.Fatalf("dot mode %t: hint visible = %t, want %t", dotMode, strings.Contains(view, dotSizeHint), wantHint)
						}
						if wantHint {
							lines := strings.Split(view, "\n")
							if len(lines) != size[1] || !strings.Contains(lines[len(lines)-2], dotSizeHint) {
								t.Fatal("the notice must stay at the bottom edge of the terminal")
							}
							advice := dotSizeAdvice
							if ansi.StringWidth(advice)+2 > size[0] {
								advice = "フォントを小さくしてね"
							}
							if !strings.HasSuffix(lines[len(lines)-1], advice+" ") {
								t.Fatal("the advice must fit in the bottom right corner")
							}
							body, _ := m.playView()
							if strings.Contains(m.menuView(), dotSizeHint) || strings.Contains(body, dotSizeHint) {
								t.Fatal("the notice must not appear inside the main content")
							}
						}
						assertFits(t, m.View().Content, size[0], size[1])
						if screen == ScreenGojuon && size[0] >= 40 && size[1] >= 18 {
							if !strings.Contains(view, "Space: つぎの もじ") || !strings.Contains(view, "Esc: メニューへ") {
								t.Fatal("the hint must leave room for the play controls")
							}
						}
					}
					next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
					m = next.(model)
					if !m.dotMode || strings.Contains(ansi.Strip(m.View().Content), dotSizeHint) {
						t.Fatal("enlarging the terminal must clear the hint and keep dot mode enabled")
					}
					if _, dotted := m.kanaDisplay(string(m.kana()[0])); !dotted {
						t.Fatal("enlarging the terminal must restore the dot glyph")
					}
				})
			}
		}
	}
}

func TestKatakanaMode(t *testing.T) {
	m := initialModel()
	if m.katakanaMode {
		t.Fatal("hiragana must be the default on startup")
	}
	menu := ansi.Strip(m.View().Content)
	if !strings.Contains(menu, "k: かな=ひらがな") || !strings.Contains(menu, "あいうえお") {
		t.Fatal("the menu must show the hiragana mode and its shortcut")
	}

	m = press(m, 'k', "k")
	if !m.katakanaMode {
		t.Fatal("k must enable katakana mode from the menu")
	}
	menu = ansi.Strip(m.View().Content)
	if !strings.Contains(menu, "k: かな=カタカナ") || !strings.Contains(menu, "アイウエオ") || !strings.Contains(menu, "カタカナ列車") {
		t.Fatal("the menu must show the katakana mode and katakana titles")
	}

	m = press(m, 'd', "d")
	for _, char := range katakana {
		display, dotted := m.kanaDisplay(string(char))
		if !dotted {
			t.Fatalf("%c is missing its dot-art glyph", char)
		}
		lines := strings.Split(ansi.Strip(display), "\n")
		if len(lines) != 14 {
			t.Fatalf("%c has %d rows, want 14", char, len(lines))
		}
		if strings.Count(ansi.Strip(display), "█") < 20 {
			t.Fatalf("%c dot art is unexpectedly empty", char)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) != 36 {
				t.Fatalf("%c row width = %d, want 36", char, ansi.StringWidth(line))
			}
		}
	}

	m = press(m, '1', "1")
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "アイウエオ") {
		t.Fatal("the play screen must use the katakana title")
	}
	m = press(m, 'k', "k")
	if !m.katakanaMode {
		t.Fatal("k must not change modes during play")
	}
	for _, want := range katakana {
		if got := m.kana()[m.kanaIndex]; got != want {
			t.Fatalf("got %c, want %c", got, want)
		}
		m = press(m, tea.KeySpace, " ")
	}
	if m.kanaIndex != 0 {
		t.Fatal("katakana did not wrap to ア")
	}

	m = press(m, tea.KeyEsc, "")
	m = press(m, '3', "3")
	for i := 0; i < 100; i++ {
		row := []rune(katakanaRows[m.questionRow])
		if !slices.Contains(katakana, row[m.hiddenIndex]) || !slices.Contains(katakana, m.replacement) {
			t.Fatal("katakana question used a character from another mode")
		}
		m.newQuestion()
	}

	m = press(m, tea.KeyEsc, "")
	m = press(m, '5', "5")
	if got := strings.Join(characters(m.rows()[m.trainRow]), ""); got != "アイウエオ" {
		t.Fatalf("katakana train started with %q", got)
	}
	m = press(m, tea.KeyEsc, "")
	m = press(m, 'k', "k")
	if m.katakanaMode {
		t.Fatal("k must switch back to hiragana")
	}
}

func TestNameRoster(t *testing.T) {
	m := initialModel()
	m = press(m, '2', "2")
	m = press(m, tea.KeyEnter, "")
	if len(m.nameRoster) != 0 {
		t.Fatal("an empty name must not be added to the roster")
	}
	next, _ := m.Update(tea.PasteMsg{Content: "たか\u3099👨‍👩‍👧q\n\t"})
	m = press(next.(model), tea.KeyBackspace, "")
	m = press(m, tea.KeyEnter, "")
	if len(m.nameRoster) != 1 || m.nameRoster[0] != "たか\u3099👨‍👩‍👧" {
		t.Fatalf("Unicode name was not added intact: %+v", m.nameRoster)
	}
	if m.nameInput != "" {
		t.Fatal("the input must be cleared after adding a name")
	}

	for i := 1; i <= 7; i++ {
		m.appendName(fmt.Sprintf("なまえ%d", i))
		m = press(m, tea.KeyEnter, "")
	}
	view := ansi.Strip(m.View().Content)
	if len(m.nameRoster) != 8 || !strings.Contains(view, "8にん") || !strings.Contains(view, "なまえ7") {
		t.Fatalf("roster did not grow or show its latest entry: %+v", m.nameRoster)
	}
	if strings.Contains(view, "なまえ1") {
		t.Fatal("a long roster must show the latest five names")
	}
	m = press(m, tea.KeyUp, "")
	m = press(m, tea.KeyUp, "")
	m = press(m, tea.KeyUp, "")
	view = ansi.Strip(m.View().Content)
	if !strings.Contains(view, "たか\u3099👨‍👩‍👧") || strings.Contains(view, "なまえ7") {
		t.Fatal("up must scroll back through the roster")
	}
	m = press(m, tea.KeyDown, "")
	if m.nameScroll != 1 {
		t.Fatalf("down must scroll toward newer names: offset %d", m.nameScroll)
	}

	m = press(m, tea.KeyEsc, "")
	m = press(m, '2', "2")
	if len(m.nameRoster) != 8 {
		t.Fatal("the roster must survive returning to the menu")
	}
	m.appendName(strings.Repeat("あ", 10000))
	if len(characters(m.nameInput)) > maxNameLength || len(m.nameInput) > 512 {
		t.Fatal("long paste exceeded the input limit")
	}
}

func TestQuestionRevealAndNext(t *testing.T) {
	for _, screen := range []Screen{ScreenMissing, ScreenMistake} {
		m := initialModel()
		m.openScreen(screen)
		for i := 0; i < 100; i++ {
			row := []rune(gojuonRows[m.questionRow])
			correct := row[m.hiddenIndex]
			if m.revealed || correct == m.replacement {
				t.Fatal("new question has an invalid replacement or is already revealed")
			}
			before, _ := m.questionView()
			if screen == ScreenMissing && !strings.Contains(ansi.Strip(before), "□") {
				t.Fatal("missing kana must be hidden")
			}
			m = press(m, tea.KeySpace, " ")
			answer, _ := m.questionView()
			if !m.revealed || !strings.Contains(ansi.Strip(answer), string(correct)) || !strings.Contains(ansi.Strip(answer), "↑") {
				t.Fatal("answer must reveal the correct kana and its position")
			}
			m = press(m, tea.KeySpace, " ")
		}
	}
}

func TestTraceByMouse(t *testing.T) {
	m := initialModel()
	m = press(m, '6', "6")
	if m.screen != ScreenTrace || m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("trace mode must enable mouse dragging")
	}
	left, top := m.traceOrigin()
	pattern := dotKanaPatterns['あ']
	row, col := -1, -1
	for y, dots := range pattern {
		for x := 0; x < dotKanaWidth; x++ {
			if dots&(1<<(dotKanaWidth-1-x)) != 0 {
				row, col = y, x
				break
			}
		}
		if row >= 0 {
			break
		}
	}
	if row < 0 {
		t.Fatal("あ has no traceable dots")
	}
	next, _ := m.Update(tea.MouseClickMsg{X: left + col*2, Y: top + row, Button: tea.MouseLeft})
	m = next.(model)
	if m.traceCount != 1 {
		t.Fatal("clicking a kana dot must color it")
	}
	next, _ = m.Update(tea.MouseReleaseMsg{Button: tea.MouseLeft})
	m = next.(model)
	next, _ = m.Update(tea.MouseMotionMsg{X: left + col*2 + 2, Y: top + row})
	m = next.(model)
	if m.traceCount != 1 {
		t.Fatal("moving after release must not color dots")
	}
	m = press(m, tea.KeySpace, " ")
	if m.traceIndex != 1 || m.traceCount != 0 {
		t.Fatal("Space must show the next clear kana")
	}
	m = press(m, tea.KeyLeft, "")
	if m.traceIndex != 0 || m.traceCount != 1 || !strings.Contains(ansi.Strip(m.View().Content), "あ を なぞろう") {
		t.Fatal("left must restore the previous kana and its tracing")
	}
	m = press(m, tea.KeyLeft, "")
	if m.traceIndex != len(gojuon)-1 || !strings.Contains(ansi.Strip(m.View().Content), "ん を なぞろう") {
		t.Fatal("left from あ must wrap to ん")
	}
	m = press(m, tea.KeyEsc, "")
	if m.screen != ScreenMenu {
		t.Fatal("Esc must return to the menu")
	}
}

func TestTraceCompletion(t *testing.T) {
	for _, katakanaMode := range []bool{false, true} {
		m := initialModel()
		m.katakanaMode = katakanaMode
		for index, char := range m.kana() {
			t.Run(string(char), func(t *testing.T) {
				m.openScreen(ScreenTrace)
				m.traceIndex = index
				if len(m.tracePraise) != 0 {
					t.Fatal("starting a new tracing game must clear its praise messages")
				}
				if strings.Contains(ansi.Strip(m.View().Content), "✨") {
					t.Fatal("an unpainted kana must not show the completion message")
				}
				left, top := m.traceOrigin()
				lastX, lastY := -1, -1
				for row, dots := range dotKanaPatterns[char] {
					for col := 0; col < dotKanaWidth; col++ {
						if dots&(1<<(dotKanaWidth-1-col)) == 0 {
							continue
						}
						if lastX >= 0 {
							m.tracePaint(lastX, lastY)
						}
						lastX, lastY = left+col*2, top+row
					}
				}
				if lastX < 0 {
					t.Fatal("kana has no traceable dots")
				}
				if m.tracePraise[index] != "" || strings.Contains(ansi.Strip(m.View().Content), "✨") {
					t.Fatal("the completion message must wait until the last dot is painted")
				}
				next, _ := m.Update(tea.MouseClickMsg{X: lastX, Y: lastY, Button: tea.MouseLeft})
				m = next.(model)
				praise := m.tracePraise[index]
				if !slices.Contains(tracePraiseMessages, praise) || !strings.Contains(ansi.Strip(m.View().Content), praise) {
					t.Fatal("painting the last dot must show the completion message")
				}
				m.tracePaint(lastX, lastY)
				next, _ = m.Update(tickMsg{})
				m = next.(model)
				if m.tracePraise[index] != praise || !strings.Contains(ansi.Strip(m.View().Content), praise) {
					t.Fatal("extra painting and timer ticks must keep the same praise message")
				}
				m = press(m, tea.KeySpace, " ")
				if strings.Contains(ansi.Strip(m.View().Content), "✨") {
					t.Fatal("the next unpainted kana must not show the completion message")
				}
				m = press(m, tea.KeyLeft, "")
				if m.tracePraise[index] != praise || !strings.Contains(ansi.Strip(m.View().Content), praise) {
					t.Fatal("returning to a completed kana must restore the completion message")
				}
			})
		}
	}
}

func TestKatakanaTrace(t *testing.T) {
	m := initialModel()
	m = press(m, 'k', "k")
	if !strings.Contains(ansi.Strip(m.View().Content), "カタカナを なぞる") {
		t.Fatal("katakana menu must name the tracing mode")
	}
	m = press(m, '6', "6")
	if m.screen != ScreenTrace || !strings.Contains(ansi.Strip(m.View().Content), "ア を なぞろう") {
		t.Fatal("katakana tracing must start at ア")
	}
	left, top := m.traceOrigin()
	pattern := dotKanaPatterns['ア']
	traceX, traceY := -1, -1
	for row, dots := range pattern {
		for col := 0; col < dotKanaWidth; col++ {
			if dots&(1<<(dotKanaWidth-1-col)) != 0 {
				traceX, traceY = left+col*2, top+row
				break
			}
		}
		if traceX >= 0 {
			break
		}
	}
	if traceX < 0 {
		t.Fatal("ア has no traceable dots")
	}
	next, _ := m.Update(tea.MouseClickMsg{X: traceX, Y: traceY, Button: tea.MouseLeft})
	m = next.(model)
	if m.traceCount != 1 {
		t.Fatal("katakana dot must be traceable")
	}
	for range katakana {
		m = press(m, tea.KeySpace, " ")
	}
	if m.traceIndex != 0 || m.traceCount != 1 || !strings.Contains(ansi.Strip(m.View().Content), "ア を なぞろう") {
		t.Fatal("katakana tracing must wrap to ア and keep its tracing")
	}
	m = press(m, tea.KeyLeft, "")
	if m.traceIndex != len(katakana)-1 || !strings.Contains(ansi.Strip(m.View().Content), "ン を なぞろう") {
		t.Fatal("left from ア must wrap to ン")
	}
}

func TestKeyboardAndViewport(t *testing.T) {
	for screen := ScreenMenu; screen <= ScreenKanaButtons; screen++ {
		m := initialModel()
		m.openScreen(screen)
		// Repeated function keys, modifiers, mouse events and release events
		// must not navigate, exit or corrupt the model.
		for i := 0; i < 100; i++ {
			for _, msg := range []tea.Msg{tea.KeyPressMsg{Code: tea.KeyF1}, tea.KeyReleaseMsg{Code: tea.KeyEnter}, tea.MouseClickMsg{}} {
				next, cmd := m.Update(msg)
				m = next.(model)
				if m.screen != screen || cmd != nil {
					t.Fatal("unrelated input changed the screen or ran a command")
				}
			}
		}
		for _, size := range [][2]int{{80, 24}, {40, 18}, {120, 40}, {20, 8}, {1, 1}, {0, 0}} {
			next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m = next.(model)
			assertFits(t, m.View().Content, size[0], size[1])
		}
		m = press(m, tea.KeyEsc, "")
		if m.screen != ScreenMenu {
			t.Fatal("Esc must always return to menu")
		}
	}
	m := initialModel()
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("q must quit from the menu")
	}
	m.openScreen(ScreenTrain)
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		t.Fatal("q must not quit during play")
	}
}

func TestTrainAnimationAndClipping(t *testing.T) {
	m := initialModel()
	m.openScreen(ScreenTrain)
	start := m.trainX
	next, cmd := m.Update(tickMsg{})
	m = next.(model)
	if m.trainX != start-1 || cmd == nil {
		t.Fatal("tick must move the train left and schedule another tick")
	}
	for x := -m.trainWidth(); x <= m.laneWidth(); x++ {
		m.trainX = x
		assertFits(t, m.trainView(), m.laneWidth(), 4)
	}
	for i := range gojuonRows {
		if m.trainRow != i {
			t.Fatal("train row out of order")
		}
		m = press(m, tea.KeySpace, " ")
	}
	if m.trainRow != 0 {
		t.Fatal("train rows must wrap")
	}
}

func assertFits(t *testing.T, view string, width, height int) {
	t.Helper()
	if !utf8.ValidString(view) {
		t.Fatal("rendering broke UTF-8")
	}
	if view == "" {
		return
	}
	lines := strings.Split(view, "\n")
	if len(lines) > height {
		t.Fatalf("view has %d lines, height %d", len(lines), height)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > width {
			t.Fatalf("view exceeds width %d: %q", width, ansi.Strip(line))
		}
	}
}
