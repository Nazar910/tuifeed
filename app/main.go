package main

import (
	"log"
	"net/http"

	tea "charm.land/bubbletea/v2"

	"tuifeed/internal/feed"
	"tuifeed/internal/tui"
)

func main() {
	svc := feed.NewService("data/feeds.json", &http.Client{})
	p := tea.NewProgram(tui.InitialModel(svc))
	if _, err := p.Run(); err != nil {
		log.Fatalf("Got unexpected error: %v", err)
	}
}
