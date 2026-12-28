package feed

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"os"

	"charm.land/glamour/v2"
	htmlToMd "github.com/JohannesKaufmann/html-to-markdown/v2"
)

type RSS struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Items       []Item `xml:"item"`
	Image       Image  `xml:"image"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
}

type Image struct {
	URL   string `xml:"url"`
	Title string `xml:"title"`
}

type Service struct {
	feedsPath  string
	httpClient *http.Client
}

func NewService(feedsPath string, httpClient *http.Client) *Service {
	return &Service{feedsPath: feedsPath, httpClient: httpClient}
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

func (s Service) FetchRSSItems(ctx context.Context) ([]RSS, error) {
	feeds, err := s.readFeeds()
	if err != nil {
		return []RSS{}, err
	}

	rssItems := make([]RSS, len(feeds))

	for i, feedURL := range feeds {
		rss, err := s.fetchFeed(ctx, feedURL)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch rss for %s", feedURL)
		}

		rssItems[i] = rss
	}

	if len(rssItems) == 0 {
		return []RSS{}, errors.New("failed to fetch any rss")
	}

	return rssItems, nil
}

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

	md, err := htmlToMd.ConvertReader(response.Body)
	if err != nil {
		return "", fmt.Errorf("error while converting html to md: %w", err)
	}

	out, err = glamour.Render(string(md), "dark")
	if err != nil {
		return "", fmt.Errorf("glamour md render: %w", err)
	}

	return out, nil
}
