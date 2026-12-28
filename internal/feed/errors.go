package feed

import "errors"

// ErrNoFeeds is returned when no RSS feeds could be loaded.
var ErrNoFeeds = errors.New("failed to fetch any rss")

// ErrEmptyFeedsList is returned when RSS feeds config was loaded
// but it contained no feeds list.
var ErrEmptyFeedsList = errors.New("feeds list of a config is empty")
