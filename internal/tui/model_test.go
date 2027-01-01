package tui_test

import (
	"context"
	"errors"
	"testing"

	"tuifeed/internal/feed"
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

func TestModel_BrowseAndBackNavigation(t *testing.T) {
	t.Parallel()

	fake := &fakeFetcher{
		feeds:       sampleFeeds(),
		articleBody: "Article headline\nArticle body",
	}
	h := newHarness(t, fake)

	// Feed list displays loaded feeds with first item selected.
	h.assertTitle("Feeds")
	h.assertItemsVisible("Feed One", "Feed Two")
	h.assertSelectedItem("Feed One")

	// Move to second feed and open its article list.
	h.press("j")
	h.assertSelectedItem("Feed Two")

	h.press("enter")
	h.assertTitle("Feed Two")
	h.assertItemsVisible("Two-A", "Two-B")
	h.assertItemsAbsent("Feed One", "One-A")
	h.assertSelectedItem("Two-A")

	// Select second article -> fetches its URL and shows viewport content.
	h.press("j")
	h.assertSelectedItem("Two-B")

	h.press("enter")
	h.runCmd()

	h.assertFetchedURLs("https://two.example.com/b")
	h.assertViewportLines("Article headline", "Article body")

	// Esc steps back to article list with selection preserved.
	h.press("esc")
	h.assertTitle("Feed Two")
	h.assertItemsVisible("Two-A", "Two-B")
	h.assertSelectedItem("Two-B")

	// Second esc steps back to feed list with selection preserved.
	h.press("esc")
	h.assertTitle("Feeds")
	h.assertItemsVisible("Feed One", "Feed Two")
	h.assertSelectedItem("Feed Two")
}

func TestModel_ArticleViewportScrolling(t *testing.T) {
	t.Parallel()

	fake := &fakeFetcher{
		feeds:       sampleFeeds(),
		articleBody: "Line 1\nLine 2\nLine 3\nLine 4",
	}
	h := newHarness(t, fake)

	h.press("enter", "enter")
	h.runCmd()

	h.resize(80, 2)
	h.assertViewportLines("Line 1", "Line 2")

	h.press("j")
	h.assertViewportLines("Line 2", "Line 3")

	h.press("k")
	h.assertViewportLines("Line 1", "Line 2")
}

func TestModel_ErrorsQuit(t *testing.T) {
	t.Parallel()

	t.Run("feed load error", func(t *testing.T) {
		t.Parallel()

		fake := &fakeFetcher{feedsErr: errors.New("failed to load feeds")}
		h := newHarness(t, fake)

		h.assertQuitWithError("failed to load feeds")
	})

	t.Run("article load error", func(t *testing.T) {
		t.Parallel()

		fake := &fakeFetcher{
			feeds:      sampleFeeds(),
			articleErr: errors.New("failed to load article"),
		}
		h := newHarness(t, fake)

		h.press("enter", "enter")
		h.runCmd()

		h.assertQuitWithError("failed to load article")
	})
}

func TestModel_Quit(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()

			h := newHarness(t, &fakeFetcher{feeds: sampleFeeds()})
			h.press(key)
			h.assertQuit()
		})
	}
}
