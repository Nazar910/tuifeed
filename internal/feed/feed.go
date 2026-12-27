package feed

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"

	htmlToMd "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/charmbracelet/glamour"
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

func (s Service) fetchFeed(ctx context.Context, url string) (RSS, error) {
	response, err := s.httpClient.Get(url)
	if err != nil {
		return RSS{}, err
	}

	defer response.Body.Close()

	var rss RSS
	err = xml.NewDecoder(response.Body).Decode(&rss)

	return rss, err
}

func (s Service) readFeeds() ([]string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current dir: %v", err)
	}

	f, err := os.Open(path.Join(dir, s.feedsPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open feeds.json file: %v", err)
	}

	defer f.Close()

	var feeds []string
	err = json.NewDecoder(f).Decode(&feeds)
	return feeds, err
}

func (s Service) FetchRSSItems(ctx context.Context) ([]RSS, error) {
	feeds, err := s.readFeeds()
	if err != nil {
		return []RSS{}, err
	}

	rssItems := make([]RSS, 0)

	for _, feedURL := range feeds {
		rss, err := s.fetchFeed(ctx, feedURL)
		if err != nil {
			fmt.Errorf("failed to fetch rss for %s", feedURL)
		}

		rssItems = append(rssItems, rss)
	}

	if len(rssItems) == 0 {
		return []RSS{}, errors.New("failed to fetch any rss")
	}

	return rssItems, nil
}

func (s Service) FetchArticle(ctx context.Context, url string) (string, error) {
	response, err := s.httpClient.Get(url)
	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	md, err := htmlToMd.ConvertReader(response.Body)
	if err != nil {
		return "", fmt.Errorf("error while converting html to md: %v", err)
	}

	out, err := glamour.Render(string(md), "dark")

	return out, err
}
