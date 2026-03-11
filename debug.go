package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

type debugLogger struct {
	file   *os.File
	logger *log.Logger
	mu     sync.Mutex
}

func newDebugLogger(enabled bool, path string) (*debugLogger, error) {
	if !enabled {
		return nil, nil
	}

	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("open debug log %s: %w", path, err)
	}

	return &debugLogger{
		file:   file,
		logger: log.New(file, "", log.LstdFlags|log.Lmicroseconds),
	}, nil
}

func (d *debugLogger) Close() error {
	if d == nil || d.file == nil {
		return nil
	}
	return d.file.Close()
}

func (d *debugLogger) LogEnvironment() {
	if d == nil {
		return
	}

	d.printf("environment TERM=%q COLORTERM=%q TERM_PROGRAM=%q TMUX=%q STY=%q ZELLIJ=%q SSH_TTY=%q",
		os.Getenv("TERM"),
		os.Getenv("COLORTERM"),
		os.Getenv("TERM_PROGRAM"),
		os.Getenv("TMUX"),
		os.Getenv("STY"),
		os.Getenv("ZELLIJ"),
		os.Getenv("SSH_TTY"),
	)
}

func (d *debugLogger) LogWindow(width, height int) {
	if d == nil {
		return
	}
	d.printf("window width=%d height=%d", width, height)
}

func (d *debugLogger) LogKey(msg tea.KeyMsg, focus paneFocus, selectedID string) {
	if d == nil {
		return
	}

	runes := make([]string, 0, len(msg.Runes))
	for _, r := range msg.Runes {
		runes = append(runes, fmt.Sprintf("%q", string(r)))
	}

	d.printf("key type=%q string=%q alt=%t paste=%t runes=[%s] focus=%s selected=%q",
		msg.Type.String(),
		msg.String(),
		msg.Alt,
		msg.Paste,
		strings.Join(runes, ","),
		focus.String(),
		selectedID,
	)
}

func (d *debugLogger) LogState(note string, focus paneFocus, selectedID string) {
	if d == nil {
		return
	}
	d.printf("state note=%q focus=%s selected=%q", note, focus.String(), selectedID)
}

func (d *debugLogger) printf(format string, args ...any) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.logger.Printf(format, args...)
}
