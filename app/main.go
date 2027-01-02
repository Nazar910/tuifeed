// Package main runs the tuifeed terminal RSS reader application.
package main

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	tea "charm.land/bubbletea/v2"

	"tuifeed/internal/feed"
	"tuifeed/internal/tui"
)

const (
	logFilePerm = 0o600
	debugLogEnv = "TUIFEED_DEBUG_LOG"
)

func main() {
	logFile := os.Getenv(debugLogEnv)

	err := run(logFile)
	if err != nil {
		log.Fatalf("Got unexpected error: %v", err)
	}
}

func run(logFile string) (err error) {
	var logger *slog.Logger
	var closeLogger func() error
	logger, closeLogger, err = prepareLogger(logFile)
	if err != nil {
		return err
	}

	defer func() {
		cerr := closeLogger()
		if cerr != nil {
			err = errors.Join(err, fmt.Errorf("failed to close logger: %w", cerr))
		}
	}()

	svc := feed.NewService("data/feeds.json", &http.Client{}, logger.With("component", "feed"))
	p := tea.NewProgram(tui.InitialModel(svc, logger.With("component", "tui")))

	_, err = p.Run()
	if err != nil {
		return fmt.Errorf("run tui: %w", err)
	}

	return nil
}

func prepareLogger(logFile string) (logger *slog.Logger, closer func() error, err error) {
	noop := func() error { return nil }
	if logFile == "" {
		return slog.New(slog.DiscardHandler), noop, nil
	}

	var f *os.File
	//nolint:gosec // Log file path is explicitly provided by the user via environment variable.
	f, err = os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logFilePerm)
	if err != nil {
		return nil, noop, fmt.Errorf("open logFile error: %w", err)
	}

	return slog.New(slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelDebug})), f.Close, nil
}
