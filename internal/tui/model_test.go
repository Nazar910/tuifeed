package tui_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"tuifeed/internal/feed"
	"tuifeed/internal/tui"
)

type fakeFetcher struct {
	feeds       []feed.RSS
	feedsErr    error
	articleBody string
	articleErr  error
	fetchedURLs []string
}

func (f *fakeFetcher) FetchRSSItems(_ context.Context) ([]feed.RSS, error) {
	if f.feedsErr != nil {
		return nil, f.feedsErr
	}

	return f.feeds, nil
}

func (f *fakeFetcher) FetchArticle(_ context.Context, url string) (string, error) {
	f.fetchedURLs = append(f.fetchedURLs, url)
	if f.articleErr != nil {
		return "", f.articleErr
	}

	return f.articleBody, nil
}

func sampleFeeds() []feed.RSS {
	return []feed.RSS{
		{
			Channel: feed.Channel{
				Title: "Feed One",
				Items: []feed.Item{
					{Title: "One-A", Link: "https://one.example.com/a"},
				},
			},
		},
		{
			Channel: feed.Channel{
				Title: "Feed Two",
				Items: []feed.Item{
					{Title: "Two-A", Link: "https://two.example.com/a"},
					{Title: "Two-B", Link: "https://two.example.com/b"},
				},
			},
		},
	}
}

func keyMsg(key string) tea.KeyPressMsg {
	switch key {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		r, _ := utf8.DecodeRuneInString(key)
		return tea.KeyPressMsg{Code: r, Text: key}
	}
}

func loadModel(t *testing.T, fetcher tui.FeedFetcher) tea.Model {
	t.Helper()

	var m tea.Model = tui.InitialModel(fetcher)

	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init() returned nil cmd")
	}

	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 2})

	return m
}

func assertQuitCmd(t *testing.T, cmd tea.Cmd) {
	t.Helper()

	if cmd == nil {
		t.Fatal("expected quit cmd, got nil")
	}

	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestModel_BrowseAndBackNavigation(t *testing.T) {
	t.Parallel()

	fake := &fakeFetcher{
		feeds:       sampleFeeds(),
		articleBody: "Article headline\nArticle body",
	}
	m := loadModel(t, fake)

	// Feed list displays loaded feeds.
	if view := m.View().Content; !strings.Contains(view, "Feed One") || !strings.Contains(view, "Feed Two") {
		t.Fatalf("feed list missing feeds:\n%s", view)
	}

	// Select second feed -> shows its articles.
	m, _ = m.Update(keyMsg("j"))
	m, _ = m.Update(keyMsg("enter"))
	if view := m.View().Content; !strings.Contains(view, "Two-A") || !strings.Contains(view, "Two-B") {
		t.Fatalf("article list missing Feed Two articles:\n%s", view)
	}

	// Select second article -> fetches its URL and shows body.
	m, _ = m.Update(keyMsg("j"))

	var cmd tea.Cmd
	m, cmd = m.Update(keyMsg("enter"))
	if cmd == nil {
		t.Fatal("expected FetchArticle cmd on enter, got nil")
	}

	m, _ = m.Update(cmd())

	wantURLs := []string{"https://two.example.com/b"}
	if !reflect.DeepEqual(fake.fetchedURLs, wantURLs) {
		t.Fatalf("fetched URLs = %v, want %v", fake.fetchedURLs, wantURLs)
	}

	if view := m.View().Content; !strings.Contains(view, "Article headline") {
		t.Fatalf("article view missing content:\n%s", view)
	}

	// Esc steps back through article list and feed list.
	m, _ = m.Update(keyMsg("esc"))
	if view := m.View().Content; !strings.Contains(view, "Two-A") {
		t.Fatalf("expected article list after esc, got:\n%s", view)
	}

	m, _ = m.Update(keyMsg("esc"))
	if view := m.View().Content; !strings.Contains(view, "Feed One") {
		t.Fatalf("expected feed list after second esc, got:\n%s", view)
	}
}

func TestModel_ErrorsQuit(t *testing.T) {
	t.Parallel()

	t.Run("feed load error", func(t *testing.T) {
		t.Parallel()

		fake := &fakeFetcher{feedsErr: errors.New("failed to load feeds")}

		var m tea.Model = tui.InitialModel(fake)

		m, cmd := m.Update(m.Init()())
		assertQuitCmd(t, cmd)

		if !strings.Contains(m.View().Content, "failed to load feeds") {
			t.Fatalf("View() = %q, want feed error", m.View().Content)
		}
	})

	t.Run("article load error", func(t *testing.T) {
		t.Parallel()

		fake := &fakeFetcher{
			feeds:      sampleFeeds(),
			articleErr: errors.New("failed to load article"),
		}
		m := loadModel(t, fake)

		m, _ = m.Update(keyMsg("enter"))

		var cmd tea.Cmd
		m, cmd = m.Update(keyMsg("enter"))
		m, quitCmd := m.Update(cmd())
		assertQuitCmd(t, quitCmd)

		if !strings.Contains(m.View().Content, "failed to load article") {
			t.Fatalf("View() = %q, want article error", m.View().Content)
		}
	})
}

func TestModel_Quit(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()

			m := loadModel(t, &fakeFetcher{feeds: sampleFeeds()})
			_, cmd := m.Update(keyMsg(key))
			assertQuitCmd(t, cmd)
		})
	}
}
