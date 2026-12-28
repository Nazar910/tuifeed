// Package feed fetches and parses RSS feeds and renders linked articles.
package feed

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"

	"charm.land/glamour/v2"
	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
)

// RSS represents the root element of an RSS feed document.
type RSS struct {
	Channel Channel `xml:"channel"`
}

// Channel contains metadata and articles for a single RSS feed.
type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Items       []Item `xml:"item"`
	Image       Image  `xml:"image"`
}

// Item represents a single entry in an RSS channel.
type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
}

// Image represents the channel logo metadata in an RSS feed.
type Image struct {
	URL   string `xml:"url"`
	Title string `xml:"title"`
}

// Service loads RSS feed definitions and fetches feeds and articles over HTTP.
type Service struct {
	feedsPath  string
	httpClient *http.Client
}

// NewService constructs a Service that reads feed URLs from feedsPath using httpClient.
func NewService(feedsPath string, httpClient *http.Client) *Service {
	return &Service{feedsPath: feedsPath, httpClient: httpClient}
}

// FetchRSSItems reads configured feed URLs and fetches and decodes each RSS feed.
func (s Service) FetchRSSItems(ctx context.Context) ([]RSS, error) {
	feeds, err := s.readFeeds()
	if err != nil {
		return []RSS{}, err
	}

	if len(feeds) == 0 {
		return []RSS{}, ErrEmptyFeedsList
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	rssItems := make([]RSS, len(feeds))
	errs := make([]error, len(feeds))

	var wg sync.WaitGroup
	for i, feedURL := range feeds {
		wg.Go(func() {
			rss, fetchErr := s.fetchFeed(ctx, feedURL)
			if fetchErr != nil {
				errs[i] = fmt.Errorf("failed to fetch rss for %s: %w", feedURL, fetchErr)
				cancel()
				return
			}

			rssItems[i] = rss
		})
	}
	wg.Wait()

	err = errors.Join(errs...)
	if err != nil {
		return nil, err
	}

	if len(rssItems) == 0 {
		return []RSS{}, ErrNoFeeds
	}

	return rssItems, nil
}

// FetchArticle downloads the HTML article at url and renders it for terminal display.
func (s Service) FetchArticle(ctx context.Context, url string) (out string, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("fetch article http request: %w", err)
	}

	response, err := s.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("fetch article http: %w", err)
	}

	defer func() {
		cerr := response.Body.Close()
		if cerr != nil {
			err = errors.Join(err, fmt.Errorf("close response error: %w", cerr))
		}
	}()

	md, err := htmltomd.ConvertReader(response.Body)
	if err != nil {
		return "", fmt.Errorf("error while converting html to md: %w", err)
	}

	out, err = glamour.Render(string(md), "dark")
	if err != nil {
		return "", fmt.Errorf("glamour md render: %w", err)
	}

	return out, nil
}

func (s Service) fetchFeed(ctx context.Context, url string) (rss RSS, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return RSS{}, fmt.Errorf("create feed http request: %w", err)
	}

	response, err := s.httpClient.Do(request)
	if err != nil {
		return RSS{}, fmt.Errorf("feed http request: %w", err)
	}

	defer func() {
		cerr := response.Body.Close()
		if cerr != nil {
			err = errors.Join(err, fmt.Errorf("close response body: %w", cerr))
		}
	}()

	err = xml.NewDecoder(response.Body).Decode(&rss)
	if err != nil {
		return RSS{}, fmt.Errorf("feed response xml decode: %w", err)
	}

	return rss, nil
}

func (s Service) readFeeds() (feeds []string, err error) {
	f, err := os.Open(s.feedsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open feeds.json file: %w", err)
	}

	defer func() {
		cerr := f.Close()
		if cerr != nil {
			err = errors.Join(err, fmt.Errorf("close file error: %w", cerr))
		}
	}()

	err = json.NewDecoder(f).Decode(&feeds)
	if err != nil {
		return nil, fmt.Errorf("feed.json content decode: %w", err)
	}

	return feeds, nil
}
