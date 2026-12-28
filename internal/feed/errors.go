package feed

import "errors"

// ErrNoFeeds is returned when no RSS feeds could be loaded.
var ErrNoFeeds = errors.New("failed to fetch any rss")
