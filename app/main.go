package main

import (
	"log"
	"net/http"

	tea "github.com/charmbracelet/bubbletea"

	"tuifeed/internal/feed"
	"tuifeed/internal/tui"
)

func main() {
	svc := feed.NewService("data/feeds.json", &http.Client{})
	p := tea.NewProgram(tui.InitialModel(svc), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Got unexpected error: %v", err)
	}
}
