package feed_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"tuifeed/internal/feed"
)

const sampleRSSOne = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Feed One</title>
    <link>https://one.example.com</link>
    <description>First test feed</description>
    <image>
      <url>https://one.example.com/logo.png</url>
      <title>Feed One Logo</title>
    </image>
    <item>
      <title>First Article</title>
      <link>https://one.example.com/articles/1</link>
      <description>Summary one</description>
      <pubDate>Mon, 01 Jan 2026 00:00:00 GMT</pubDate>
      <guid>guid-1</guid>
    </item>
  </channel>
</rss>`

const sampleRSSTwo = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Feed Two</title>
    <link>https://two.example.com</link>
    <description>Second test feed</description>
    <item>
      <title>Second Article</title>
      <link>https://two.example.com/articles/2</link>
      <description>Summary two</description>
      <pubDate>Tue, 02 Jan 2026 00:00:00 GMT</pubDate>
      <guid>guid-2</guid>
    </item>
  </channel>
</rss>`

func writeFeedsFile(t *testing.T, content string) string {
	t.Helper()

	feedsPath := filepath.Join(t.TempDir(), "feeds.json")

	err := os.WriteFile(feedsPath, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("failed to write feeds file: %v", err)
	}

	return feedsPath
}

func writeFeedURLsFile(t *testing.T, urls []string) string {
	t.Helper()

	raw, err := json.Marshal(urls)
	if err != nil {
		t.Fatalf("failed to marshal feed URLs: %v", err)
	}

	return writeFeedsFile(t, string(raw))
}

func writeResponse(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()

	_, err := w.Write([]byte(body))
	if err != nil {
		t.Errorf("failed to write HTTP response: %v", err)
	}
}

func TestService_FetchRSSItems_Success(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("/feed1.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		writeResponse(t, w, sampleRSSOne)
	})
	mux.HandleFunc("/feed2.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		writeResponse(t, w, sampleRSSTwo)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	feedsPath := writeFeedURLsFile(t, []string{
		srv.URL + "/feed1.xml",
		srv.URL + "/feed2.xml",
	})

	svc := feed.NewService(feedsPath, srv.Client(), slog.New(slog.DiscardHandler))

	got, err := svc.FetchRSSItems(t.Context())
	if err != nil {
		t.Fatalf("FetchRSSItems() unexpected error: %v", err)
	}

	want := []feed.RSS{
		{
			Channel: feed.Channel{
				Title:       "Feed One",
				Link:        "https://one.example.com",
				Description: "First test feed",
				Image: feed.Image{
					URL:   "https://one.example.com/logo.png",
					Title: "Feed One Logo",
				},
				Items: []feed.Item{
					{
						Title:       "First Article",
						Link:        "https://one.example.com/articles/1",
						Description: "Summary one",
						PubDate:     "Mon, 01 Jan 2026 00:00:00 GMT",
						GUID:        "guid-1",
					},
				},
			},
		},
		{
			Channel: feed.Channel{
				Title:       "Feed Two",
				Link:        "https://two.example.com",
				Description: "Second test feed",
				Items: []feed.Item{
					{
						Title:       "Second Article",
						Link:        "https://two.example.com/articles/2",
						Description: "Summary two",
						PubDate:     "Tue, 02 Jan 2026 00:00:00 GMT",
						GUID:        "guid-2",
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FetchRSSItems() mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestService_FetchRSSItems_Errors(t *testing.T) {
	t.Parallel()

	t.Run("missing feeds file", func(t *testing.T) {
		t.Parallel()

		missingPath := filepath.Join(t.TempDir(), "does-not-exist.json")
		svc := feed.NewService(missingPath, http.DefaultClient, slog.New(slog.DiscardHandler))

		_, err := svc.FetchRSSItems(t.Context())
		if err == nil {
			t.Fatal("FetchRSSItems() expected error for missing file, got nil")
		}
	})

	t.Run("invalid json in feeds file", func(t *testing.T) {
		t.Parallel()

		feedsPath := writeFeedsFile(t, "{not-valid-json")
		svc := feed.NewService(feedsPath, http.DefaultClient, slog.New(slog.DiscardHandler))

		_, err := svc.FetchRSSItems(t.Context())
		if err == nil {
			t.Fatal("FetchRSSItems() expected error for invalid JSON, got nil")
		}
	})

	t.Run("empty feeds list", func(t *testing.T) {
		t.Parallel()

		feedsPath := writeFeedURLsFile(t, []string{})
		svc := feed.NewService(feedsPath, http.DefaultClient, slog.New(slog.DiscardHandler))

		_, err := svc.FetchRSSItems(t.Context())
		if err == nil {
			t.Fatal("FetchRSSItems() expected error for empty feeds list, got nil")
		}
	})

	t.Run("invalid rss xml", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			writeResponse(t, w, "<rss><unclosed>")
		}))
		t.Cleanup(srv.Close)

		feedsPath := writeFeedURLsFile(t, []string{srv.URL})
		svc := feed.NewService(feedsPath, srv.Client(), slog.New(slog.DiscardHandler))

		_, err := svc.FetchRSSItems(t.Context())
		if err == nil {
			t.Fatal("FetchRSSItems() expected error for invalid XML, got nil")
		}
	})

	t.Run("http request failure", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		closedURL := srv.URL
		client := srv.Client()
		srv.Close()

		feedsPath := writeFeedURLsFile(t, []string{closedURL})
		svc := feed.NewService(feedsPath, client, slog.New(slog.DiscardHandler))

		_, err := svc.FetchRSSItems(t.Context())
		if err == nil {
			t.Fatal("FetchRSSItems() expected error for unreachable server, got nil")
		}
	})
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// removes ANSI escape code glamour adds when rendering md.
func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func TestService_FetchArticle_Success(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		writeResponse(t, w, `<html><body><h1>Hello TUI</h1><p>Article body content.</p></body></html>`)
	}))
	t.Cleanup(srv.Close)

	svc := feed.NewService("", srv.Client(), slog.New(slog.DiscardHandler))

	got, err := svc.FetchArticle(t.Context(), srv.URL)
	if err != nil {
		t.Fatalf("FetchArticle() unexpected error: %v", err)
	}

	plain := stripANSI(got)

	if !strings.Contains(plain, "Hello TUI") {
		t.Errorf("FetchArticle() output missing heading %q:\n%s", "Hello TUI", plain)
	}

	if !strings.Contains(plain, "Article body content.") {
		t.Errorf("FetchArticle() output missing paragraph %q:\n%s", "Article body content.", plain)
	}
}

func TestService_FetchArticle_Errors(t *testing.T) {
	t.Parallel()

	t.Run("http request failure", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		closedURL := srv.URL
		client := srv.Client()
		srv.Close()

		svc := feed.NewService("", client, slog.New(slog.DiscardHandler))

		_, err := svc.FetchArticle(t.Context(), closedURL)
		if err == nil {
			t.Fatal("FetchArticle() expected error for unreachable server, got nil")
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		t.Parallel()

		svc := feed.NewService("", http.DefaultClient, slog.New(slog.DiscardHandler))

		_, err := svc.FetchArticle(t.Context(), "://bad-url")
		if err == nil {
			t.Fatal("FetchArticle() expected error for invalid URL, got nil")
		}
	})
}
