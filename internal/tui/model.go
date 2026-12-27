package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tuifeed/internal/feed"
)

type Mode int

const (
	RssSelect Mode = iota
	ArticleSelect
	ArticleView
)

type Model struct {
	fetcher FeedFetcher

	mode Mode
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

type FeedFetcher interface {
	FetchRSSItems(ctx context.Context) ([]feed.RSS, error)
	FetchArticle(ctx context.Context, url string) (string, error)
}

func InitialModel(fetcher FeedFetcher) Model {
	return Model{fetcher: fetcher}
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type (
	rssLoadSuccess     struct{ rssItems []feed.RSS }
	articleLoadSuccess struct{ body []string }
)

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		rssItems, err := m.fetcher.FetchRSSItems(context.TODO())
		if err != nil {
			return errMsg{err}
		}

		return rssLoadSuccess{rssItems}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	case rssLoadSuccess:
		m.rssItems = msg.rssItems
		m.mode = RssSelect
		return m, nil
	case articleLoadSuccess:
		m.body = msg.body
		m.article.bodyLen = len(m.body)
		m.article.step = 10
		m.article.start = 0
		m.mode = ArticleView
		return m, nil
	case tea.WindowSizeMsg:
		// reset to the start of the article for now
		m.article.viewHeight = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.mode == RssSelect && m.rssCursor > 0 {
				m.rssCursor--
			}
			if m.mode == ArticleSelect && m.articleCursor > 0 {
				m.articleCursor--
			}
			if m.mode == ArticleView {
				m.article.up()
			}
		case "down", "j":
			if m.mode == RssSelect && m.rssCursor < len(m.rssItems)-1 {
				m.rssCursor++
			}
			if m.mode == ArticleSelect && m.articleCursor < len(m.rssItems[m.rssSelected].Channel.Items)-1 {
				m.articleCursor++
			}
			if m.mode == ArticleView {
				m.article.down()
			}
		case "enter":
			if m.mode == RssSelect {
				m.rssSelected = m.rssCursor
				m.mode = ArticleSelect
			} else if m.mode == ArticleSelect {
				m.articleSelected = m.articleCursor
				l := m.rssItems[m.rssSelected].Channel.Items[m.articleSelected].Link
				return m, func() tea.Msg {
					body, err := m.fetcher.FetchArticle(context.TODO(), l)
					if err != nil {
						return errMsg{err}
					}

					return articleLoadSuccess{body: strings.Split(body, "\n")}
				}
			}
		case "esc":
			if m.mode > 0 {
				m.mode--
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return m.err.Error()
	}

	if m.mode == RssSelect {
		return renderRssSelect(m)
	}

	if m.mode == ArticleSelect {
		return renderArticleSelect(m)
	}

	if m.mode == ArticleView {
		return renderArticleView(m)
	}

	return "There will be list of articles here someday"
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
