package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var ticketsDir string
	var theme string
	var debugKeys bool
	var debugLogPath string

	flag.StringVar(&ticketsDir, "tickets-dir", "", "path to .tickets directory or repo root containing it")
	flag.StringVar(&theme, "theme", "dark", "preview theme: dark or light")
	flag.BoolVar(&debugKeys, "debug-keys", false, "log raw key events and terminal context")
	flag.StringVar(&debugLogPath, "debug-log", "browser-debug.log", "path to debug log file")
	flag.Parse()

	resolvedDir, err := resolveTicketsDir(ticketsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "browser: %v\n", err)
		os.Exit(1)
	}

	debug, err := newDebugLogger(debugKeys, debugLogPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "browser: %v\n", err)
		os.Exit(1)
	}
	if debug != nil {
		defer debug.Close()
		debug.LogEnvironment()
	}

	app, err := newModel(resolvedDir, theme, debug)
	if err != nil {
		fmt.Fprintf(os.Stderr, "browser: %v\n", err)
		os.Exit(1)
	}

	program := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "browser: %v\n", err)
		os.Exit(1)
	}
}

func resolveTicketsDir(flagValue string) (string, error) {
	candidates := []string{}
	if flagValue != "" {
		candidates = append(candidates, flagValue)
	}
	if env := os.Getenv("TICKETS_DIR"); env != "" {
		candidates = append(candidates, env)
	}

	for _, candidate := range candidates {
		dir, err := normalizeTicketsDir(candidate)
		if err == nil {
			return dir, nil
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	current := wd
	for {
		dir, err := normalizeTicketsDir(filepath.Join(current, ".tickets"))
		if err == nil {
			return dir, nil
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return "", fmt.Errorf("could not find .tickets directory from %s", wd)
}

func normalizeTicketsDir(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty tickets dir")
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", abs)
	}

	if filepath.Base(abs) == ".tickets" {
		return abs, nil
	}

	nested := filepath.Join(abs, ".tickets")
	nestedInfo, err := os.Stat(nested)
	if err == nil && nestedInfo.IsDir() {
		return nested, nil
	}

	return "", fmt.Errorf("%s is not a .tickets directory and does not contain one", abs)
}
