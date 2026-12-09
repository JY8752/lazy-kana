package main

import (
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rivo/uniseg"
)

type Screen int

const (
	ScreenMenu Screen = iota
	ScreenGojuon
	ScreenName
	ScreenMissing
	ScreenMistake
	ScreenTrain
	ScreenTrace
	ScreenFishing
	ScreenKanaButtons
	ScreenIce
	ScreenStickers
)

const maxNameLength = 32

var hiraganaMenuItems = []string{"あいうえお 📖", "おなまえ 🏷️", "むし食い 🐛", "まちがい探し 🔍", "ひらがな列車 🚂", "ひらがなを なぞる 🖍", "ひらがなつり 🎣", "ひらがなボタン 🔘", "こおりの あいうえお 🧊", "ひらがなシールちょう 🟣"}

var katakanaMenuItems = []string{"アイウエオ 📖", "おなまえ 🏷️", "むし食い 🐛", "まちがい探し 🔍", "カタカナ列車 🚂", "カタカナを なぞる 🖍", "カタカナつり 🎣", "カタカナボタン 🔘", "こおりの アイウエオ 🧊", "カタカナシールちょう 🟣"}

type tickMsg time.Time

type model struct {
	screen        Screen
	width, height int
	selected      int
	dotMode       bool
	katakanaMode  bool
	kanaIndex     int
	color         int
	ticks         int
	nameInput     string
	nameRoster    []string
	nameScroll    int
	questionRow   int
	hiddenIndex   int
	replacement   rune
	revealed      bool
	trainRow      int
	trainX        int
	traceIndex    int
	traceMarks    [14]uint32
	traceHistory  map[int][14]uint32
	tracePraise   map[int]string
	traceCount    int
	traceDragging bool
	fishing       fishingState
	kanaButtons   kanaButtonsState
	ice           iceState
	stickerAlbums struct{ hiragana, katakana int }
}

func initialModel() model {
	return model{width: 80, height: 24}
}

func nextTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return nextTick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(0, msg.Width), max(0, msg.Height)
		m.trainX = min(m.trainX, m.laneWidth())
	case tickMsg:
		if m.screen == ScreenIce {
			m.tickIce()
		}
		// One timer chain for the whole app: changing screens never adds timers.
		m.ticks = (m.ticks + 1) % 8
		if m.ticks == 0 {
			m.nextColor()
		}
		if m.screen == ScreenTrain {
			m.trainX--
			if m.trainX < -m.trainWidth() {
				m.trainX = m.laneWidth()
			}
		}
		if m.screen == ScreenFishing && m.fishing.caught && m.fishing.liftTick < fishingLiftTicks {
			m.fishing.liftTick++
		}
		return m, nextTick()
	case tea.PasteMsg:
		if m.screen == ScreenName {
			m.appendName(msg.Content)
		}
	case tea.MouseClickMsg:
		if m.screen == ScreenStickers && msg.Button == tea.MouseLeft {
			m.stickerClick(msg.X, msg.Y)
		}
		if m.screen == ScreenIce && msg.Button == tea.MouseLeft {
			m.iceClick(msg.X, msg.Y)
		}
		if m.screen == ScreenKanaButtons && msg.Button == tea.MouseLeft {
			m.clickKanaButton(msg.X, msg.Y)
		}
		if m.screen == ScreenFishing && msg.Button == tea.MouseLeft {
			m.fishingClick(msg.X, msg.Y)
		}
		if m.screen == ScreenTrace && msg.Button == tea.MouseLeft {
			m.traceDragging = true
			m.tracePaint(msg.X, msg.Y)
		}
	case tea.MouseMotionMsg:
		if m.screen == ScreenTrace && m.traceDragging {
			m.tracePaint(msg.X, msg.Y)
		}
	case tea.MouseReleaseMsg:
		m.traceDragging = false
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.screen = ScreenMenu
			return m, nil
		}
		if m.screen == ScreenMenu {
			switch key {
			case "q":
				return m, tea.Quit
			case "up":
				m.selected = (m.selected + len(hiraganaMenuItems) - 1) % len(hiraganaMenuItems)
			case "down":
				m.selected = (m.selected + 1) % len(hiraganaMenuItems)
			case "enter":
				m.openScreen(Screen(m.selected + 1))
			case "d":
				m.dotMode = !m.dotMode
			case "k":
				m.katakanaMode = !m.katakanaMode
			case "0":
				m.selected = int(ScreenStickers) - 1
				m.openScreen(ScreenStickers)
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				m.selected = int(key[0] - '1')
				m.openScreen(Screen(m.selected + 1))
			}
			return m, nil
		}
		if m.screen == ScreenStickers {
			m.stickerKey(key)
			return m, nil
		}
		if m.screen == ScreenIce {
			m.iceKey(key)
			return m, nil
		}
		if m.screen == ScreenFishing {
			m.fishingKey(key)
			return m, nil
		}
		if m.screen == ScreenKanaButtons {
			m.kanaButtonKey(key)
			return m, nil
		}
		if m.screen == ScreenName {
			switch key {
			case "enter":
				name := strings.TrimSpace(m.nameInput)
				if name != "" {
					m.nameRoster = append(m.nameRoster, name)
					m.nameScroll = max(0, len(m.nameRoster)-5)
				}
				m.nameInput = ""
			case "up":
				m.nameScroll = max(0, m.nameScroll-1)
			case "down":
				m.nameScroll = min(max(0, len(m.nameRoster)-5), m.nameScroll+1)
			case "backspace", "delete":
				chars := characters(m.nameInput)
				if len(chars) > 0 {
					m.nameInput = strings.Join(chars[:len(chars)-1], "")
				}
			default:
				// Text is empty for function keys and modified shortcuts.
				m.appendName(msg.Text)
			}
			return m, nil
		}
		if m.screen == ScreenTrace && key == "left" {
			m.changeTrace(-1)
			m.nextColor()
			return m, nil
		}
		if key == "space" || key == " " {
			m.nextColor()
			switch m.screen {
			case ScreenGojuon:
				m.kanaIndex = (m.kanaIndex + 1) % len(m.kana())
			case ScreenMissing, ScreenMistake:
				if m.revealed {
					m.newQuestion()
				} else {
					m.revealed = true
				}
			case ScreenTrain:
				m.trainRow = (m.trainRow + 1) % len(m.rows())
				m.trainX = m.laneWidth() - 2
			case ScreenTrace:
				m.changeTrace(1)
			}
		}
	}
	return m, nil
}

func (m *model) openScreen(screen Screen) {
	m.screen = screen
	switch screen {
	case ScreenIce:
		m.ice = iceState{}
		m.dealIce()
	case ScreenKanaButtons:
		m.kanaButtons = kanaButtonsState{}
	case ScreenFishing:
		m.fishing = fishingState{}
		m.newFishingRound()
	case ScreenGojuon:
		m.kanaIndex = 0
	case ScreenMissing, ScreenMistake:
		m.newQuestion()
	case ScreenTrain:
		m.trainRow = 0
		m.trainX = m.laneWidth() - 2
	case ScreenTrace:
		m.traceIndex = 0
		m.traceMarks = [14]uint32{}
		m.traceHistory = make(map[int][14]uint32)
		m.tracePraise = make(map[int]string)
		m.traceCount = 0
		m.traceDragging = false
	}
}

func (m *model) nextColor() { m.color = (m.color + 1) % len(palette) }

func (m model) rows() []string {
	if m.katakanaMode {
		return katakanaRows
	}
	return gojuonRows
}

func (m model) kana() []rune {
	if m.katakanaMode {
		return katakana
	}
	return gojuon
}

func (m model) currentMenuItems() []string {
	if m.katakanaMode {
		return katakanaMenuItems
	}
	return hiraganaMenuItems
}

func (m *model) newQuestion() {
	rows := m.rows()
	kana := m.kana()
	m.questionRow = rand.IntN(len(rows))
	row := []rune(rows[m.questionRow])
	m.hiddenIndex = rand.IntN(len(row))
	// Choose a different kana without retries, even if keys are mashed.
	correct := row[m.hiddenIndex]
	index := slices.Index(kana, correct)
	m.replacement = kana[(index+1+rand.IntN(len(kana)-1))%len(kana)]
	m.revealed = false
}

// Grapheme clusters keep combining marks and emoji sequences together.
func characters(s string) []string {
	var result []string
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		result = append(result, g.Str())
	}
	return result
}

func (m *model) appendName(text string) {
	// Bound both input bytes and character count; discard terminal controls.
	var b strings.Builder
	for _, r := range text {
		if b.Len()+len(m.nameInput)+utf8.RuneLen(r) > 512 {
			break
		}
		if unicode.IsPrint(r) || r == '\u200d' {
			b.WriteRune(r)
		}
	}
	chars := characters(m.nameInput + b.String())
	m.nameInput = strings.Join(chars[:min(len(chars), maxNameLength)], "")
}
