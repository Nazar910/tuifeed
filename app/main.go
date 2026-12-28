// Package main runs the tuifeed terminal RSS reader application.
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
	_, err := p.Run()
	if err != nil {
		log.Fatalf("Got unexpected error: %v", err)
	}
}
