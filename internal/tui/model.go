// Package tui implements the Bubble Tea terminal user interface for browsing RSS feeds.
package tui

import (
	"context"
	"log/slog"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"tuifeed/internal/feed"
)

type mode int

const (
	rssSelect mode = iota
	articleSelect
	articleView
)

// Model holds the state of the tuifeed Bubble Tea application.
type Model struct {
	fetcher FeedFetcher
	logger  *slog.Logger

	mode mode

	feedList    list.Model
	articleList list.Model

	viewport viewport.Model

	err error
}

// FeedFetcher retrieves RSS feeds and rendered article content for the TUI.
type FeedFetcher interface {
	FetchRSSItems(ctx context.Context) ([]feed.RSS, error)
	FetchArticle(ctx context.Context, url string) (string, error)
}

// InitialModel returns the starting TUI model wired to the given fetcher.
func InitialModel(fetcher FeedFetcher, logger *slog.Logger) Model {
	feedList := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	feedList.Title = "Feeds"
	feedList.DisableQuitKeybindings()
	feedList.SetFilteringEnabled(false)

	articleDelegate := list.NewDefaultDelegate()
	articleDelegate.ShowDescription = false

	articleList := list.New(nil, articleDelegate, 0, 0)
	articleList.Title = "Articles"
	articleList.DisableQuitKeybindings()
	articleList.SetFilteringEnabled(false)

	return Model{
		fetcher:     fetcher,
		logger:      logger,
		feedList:    feedList,
		articleList: articleList,
		viewport:    viewport.New(),
	}
}

type errMsg struct{ err error }

type (
	rssLoadSuccess     struct{ rssItems []feed.RSS }
	articleLoadSuccess struct{ body string }
)

// Init starts loading RSS feeds when the TUI program begins.
func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		rssItems, err := m.fetcher.FetchRSSItems(context.TODO())
		if err != nil {
			return errMsg{err}
		}

		return rssLoadSuccess{rssItems}
	}
}

// Update processes incoming Bubble Tea messages and returns the updated model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	case rssLoadSuccess:
		cmd := m.feedList.SetItems(toRSSItems(msg.rssItems))
		m.mode = rssSelect
		return m, cmd
	case articleLoadSuccess:
		m.viewport.SetContent(msg.body)
		m.viewport.GotoTop()
		m.mode = articleView
		return m, nil
	case tea.WindowSizeMsg:
		m.feedList.SetSize(msg.Width, msg.Height)
		m.articleList.SetSize(msg.Width, msg.Height)
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height)
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	}

	return m, nil
}

// View renders the current TUI screen based on the active mode.
func (m Model) View() tea.View {
	var content string

	switch {
	case m.err != nil:
		content = m.err.Error()
	case m.mode == rssSelect:
		content = m.feedList.View()
	case m.mode == articleSelect:
		content = m.articleList.View()
	case m.mode == articleView:
		content = m.viewport.View()
	}

	v := tea.NewView(content)
	v.AltScreen = true

	return v
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.mode {
	case rssSelect:
		selected, ok := m.feedList.SelectedItem().(rssItem)
		if !ok {
			return m, nil
		}

		cmd := m.articleList.SetItems(toArticleItems(selected.rss.Channel.Items))
		m.articleList.ResetSelected()
		m.articleList.Title = selected.Title()

		m.mode = articleSelect

		return m, cmd
	case articleSelect:
		selected, ok := m.articleList.SelectedItem().(articleItem)
		if !ok {
			return m, nil
		}
		return m, func() tea.Msg {
			body, err := m.fetcher.FetchArticle(context.TODO(), selected.item.Link)
			if err != nil {
				return errMsg{err}
			}

			return articleLoadSuccess{body: body}
		}
	case articleView: // no-op
	}

	return m, nil
}

func (m Model) updateActiveComponent(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch m.mode {
	case rssSelect:
		m.feedList, cmd = m.feedList.Update(msg)
	case articleSelect:
		m.articleList, cmd = m.articleList.Update(msg)
	case articleView:
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

func (m Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "enter":
		return m.handleEnter()
	case "esc":
		if m.mode > rssSelect {
			m.mode--
		}
	default:
		return m.updateActiveComponent(msg)
	}

	return m, nil
}
