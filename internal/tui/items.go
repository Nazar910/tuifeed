package tui

import (
	"charm.land/bubbles/v2/list"

	"tuifeed/internal/feed"
)

type rssItem struct {
	rss feed.RSS
}

func (r rssItem) Title() string       { return r.rss.Channel.Title }
func (r rssItem) Description() string { return r.rss.Channel.Description }
func (r rssItem) FilterValue() string { return r.rss.Channel.Title }

func toRSSItems(rssEntries []feed.RSS) []list.Item {
	ret := make([]list.Item, len(rssEntries))

	for i := range rssEntries {
		ret[i] = rssItem{rssEntries[i]}
	}

	return ret
}

type articleItem struct {
	item feed.Item
}

func (a articleItem) Title() string       { return a.item.Title }
func (a articleItem) Description() string { return a.item.Description }
func (a articleItem) FilterValue() string { return a.item.Title }

func toArticleItems(articleEntries []feed.Item) []list.Item {
	ret := make([]list.Item, len(articleEntries))

	for i := range articleEntries {
		ret[i] = articleItem{articleEntries[i]}
	}

	return ret
}
