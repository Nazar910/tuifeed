// Package tui implements the Bubble Tea terminal user interface for browsing RSS feeds.
package tui

import (
	"context"
	"fmt"
	"strings"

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

	mode mode
	// article body in view mode
	// each elem is a line
	body []string

	article article

	rssItems []feed.RSS

	rssCursor   int
	rssSelected int

	articleCursor   int
	articleSelected int

	err error
}

type article struct {
	start      int
	viewHeight int
	bodyLen    int
	step       int
}

func (a *article) up() {
	step := a.step
	if a.start-a.step < 0 {
		step = a.start
	}
	a.start -= step
}

func (a *article) down() {
	step := a.step
	end := a.start + a.viewHeight
	if end+a.step >= a.bodyLen {
		step = a.bodyLen - end
	}
	a.start += step
}

// FeedFetcher retrieves RSS feeds and rendered article content for the TUI.
type FeedFetcher interface {
	FetchRSSItems(ctx context.Context) ([]feed.RSS, error)
	FetchArticle(ctx context.Context, url string) (string, error)
}

// InitialModel returns the starting TUI model wired to the given fetcher.
func InitialModel(fetcher FeedFetcher) Model {
	return Model{fetcher: fetcher}
}

type errMsg struct{ err error }

type (
	rssLoadSuccess     struct{ rssItems []feed.RSS }
	articleLoadSuccess struct{ body []string }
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
		m.rssItems = msg.rssItems
		m.mode = rssSelect
		return m, nil
	case articleLoadSuccess:
		m.body = msg.body
		m.article.bodyLen = len(m.body)
		m.article.step = 10
		m.article.start = 0
		m.mode = articleView
		return m, nil
	case tea.WindowSizeMsg:
		// reset to the start of the article for now
		m.article.viewHeight = msg.Height
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg.String())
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
		content = renderRssSelect(m)
	case m.mode == articleSelect:
		content = renderArticleSelect(m)
	case m.mode == articleView:
		content = renderArticleView(m)
	default:
		content = "There will be list of articles here someday"
	}

	v := tea.NewView(content)
	v.AltScreen = true

	return v
}

func (m Model) moveUp() (tea.Model, tea.Cmd) {
	if m.mode == rssSelect && m.rssCursor > 0 {
		m.rssCursor--
	}
	if m.mode == articleSelect && m.articleCursor > 0 {
		m.articleCursor--
	}
	if m.mode == articleView {
		m.article.up()
	}

	return m, nil
}

func (m Model) moveDown() (tea.Model, tea.Cmd) {
	if m.mode == rssSelect && m.rssCursor < len(m.rssItems)-1 {
		m.rssCursor++
	}
	if m.mode == articleSelect && m.articleCursor < len(m.rssItems[m.rssSelected].Channel.Items)-1 {
		m.articleCursor++
	}
	if m.mode == articleView {
		m.article.down()
	}

	return m, nil
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.mode {
	case rssSelect:
		m.rssSelected = m.rssCursor
		m.mode = articleSelect
	case articleSelect:
		m.articleSelected = m.articleCursor
		l := m.rssItems[m.rssSelected].Channel.Items[m.articleSelected].Link
		return m, func() tea.Msg {
			body, err := m.fetcher.FetchArticle(context.TODO(), l)
			if err != nil {
				return errMsg{err}
			}

			return articleLoadSuccess{body: strings.Split(body, "\n")}
		}
	case articleView: // no-op
	}

	return m, nil
}

func (m Model) handleKeyPress(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		return m.moveUp()
	case "down", "j":
		return m.moveDown()
	case "enter":
		return m.handleEnter()
	case "esc":
		if m.mode > 0 {
			m.mode--
		}
	default: // no-op
	}

	return m, nil
}

func renderRssSelect(m Model) string {
	var sb strings.Builder

	for i, rss := range m.rssItems {
		cursor := " "
		if i == m.rssCursor {
			cursor = ">"
		}
		checked := " "
		if i == m.rssSelected {
			checked = "x"
		}
		s := fmt.Sprintf("%s [%s] %s\n", cursor, checked, rss.Channel.Title)
		sb.WriteString(s)
	}

	return sb.String()
}

func renderArticleSelect(m Model) string {
	var sb strings.Builder

	for i, item := range m.rssItems[m.rssSelected].Channel.Items {
		cursor := " "
		if i == m.articleCursor {
			cursor = ">"
		}
		checked := " "
		if i == m.articleSelected {
			checked = "x"
		}
		s := fmt.Sprintf("%s [%s] %s\n", cursor, checked, item.Title)
		sb.WriteString(s)
	}

	return sb.String()
}

func renderArticleView(m Model) string {
	return strings.Join(m.body[m.article.start:m.article.start+m.article.viewHeight], "\n")
}
