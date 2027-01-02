package tui_test

import (
	"log/slog"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"tuifeed/internal/tui"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

type tuiHarness struct {
	t       *testing.T
	model   tea.Model
	lastCmd tea.Cmd
	fetcher *fakeFetcher
}

func newHarness(t *testing.T, fake *fakeFetcher) *tuiHarness {
	t.Helper()

	var m tea.Model = tui.InitialModel(fake, slog.New(slog.DiscardHandler))

	initCmd := m.Init()
	if initCmd == nil {
		t.Fatal("Init() returned nil cmd")
	}

	m, loadCmd := m.Update(initCmd())
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	return &tuiHarness{
		t:       t,
		model:   m,
		lastCmd: loadCmd,
		fetcher: fake,
	}
}

func keyMsg(key string) tea.KeyPressMsg {
	switch key {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		r, _ := utf8.DecodeRuneInString(key)
		return tea.KeyPressMsg{Code: r, Text: key}
	}
}

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func (h *tuiHarness) press(keys ...string) {
	h.t.Helper()

	for _, key := range keys {
		h.model, h.lastCmd = h.model.Update(keyMsg(key))
	}
}

func (h *tuiHarness) runCmd() {
	h.t.Helper()

	if h.lastCmd == nil {
		h.t.Fatal("expected non-nil cmd, got nil")
	}

	h.model, h.lastCmd = h.model.Update(h.lastCmd())
}

func (h *tuiHarness) resize(width, height int) {
	h.t.Helper()

	h.model, _ = h.model.Update(tea.WindowSizeMsg{Width: width, Height: height})
}

func (h *tuiHarness) plainView() string {
	h.t.Helper()

	return stripANSI(h.model.View().Content)
}

func (h *tuiHarness) viewLines() []string {
	h.t.Helper()

	return strings.Split(h.plainView(), "\n")
}

func (h *tuiHarness) assertTitle(want string) {
	h.t.Helper()

	for _, line := range h.viewLines() {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if trimmed != want {
			h.t.Fatalf("list title = %q, want %q\nfull view:\n%s", trimmed, want, h.plainView())
		}

		return
	}

	h.t.Fatalf("empty view, want title %q", want)
}

func (h *tuiHarness) assertItemsVisible(titles ...string) {
	h.t.Helper()

	view := h.plainView()
	for _, title := range titles {
		if !strings.Contains(view, title) {
			h.t.Fatalf("expected item %q in view:\n%s", title, view)
		}
	}
}

func (h *tuiHarness) assertItemsAbsent(titles ...string) {
	h.t.Helper()

	view := h.plainView()
	for _, title := range titles {
		if strings.Contains(view, title) {
			h.t.Fatalf("unexpected item %q in view:\n%s", title, view)
		}
	}
}

func (h *tuiHarness) assertSelectedItem(wantTitle string) {
	h.t.Helper()

	for _, line := range h.viewLines() {
		trimmed := strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(trimmed, "│"); ok {
			if strings.TrimSpace(rest) == wantTitle {
				return
			}
		}
	}

	h.t.Fatalf("expected selected item %q in view:\n%s", wantTitle, h.plainView())
}

func (h *tuiHarness) assertViewportLines(wantLines ...string) {
	h.t.Helper()

	rawLines := h.viewLines()
	gotLines := make([]string, len(rawLines))
	for i, line := range rawLines {
		gotLines[i] = strings.TrimRight(line, " ")
	}

	for len(gotLines) > 0 && gotLines[len(gotLines)-1] == "" {
		gotLines = gotLines[:len(gotLines)-1]
	}

	if !reflect.DeepEqual(gotLines, wantLines) {
		h.t.Fatalf("viewport lines = %q, want %q", gotLines, wantLines)
	}
}

func (h *tuiHarness) assertFetchedURLs(want ...string) {
	h.t.Helper()

	if !reflect.DeepEqual(h.fetcher.fetchedURLs, want) {
		h.t.Fatalf("fetched URLs = %v, want %v", h.fetcher.fetchedURLs, want)
	}
}

func (h *tuiHarness) assertQuit() {
	h.t.Helper()

	if h.lastCmd == nil {
		h.t.Fatal("expected quit cmd, got nil")
	}

	msg := h.lastCmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		h.t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}

func (h *tuiHarness) assertQuitWithError(wantErr string) {
	h.t.Helper()

	h.assertQuit()

	if got := h.plainView(); got != wantErr {
		h.t.Fatalf("error view = %q, want %q", got, wantErr)
	}
}
