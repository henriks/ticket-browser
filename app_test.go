package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestViewFitsWindowHeight(t *testing.T) {
	dir := t.TempDir()

	writeTicket(t, dir, "epic-1.md", `---
id: epic-1
type: epic
---
# Epic
`)
	writeTicket(t, dir, "task-1.md", `---
id: task-1
parent: epic-1
---
# Child 1
`)

	m, err := newModel(dir, "dark", nil)
	if err != nil {
		t.Fatalf("newModel: %v", err)
	}

	data, err := loadTickets(dir)
	if err != nil {
		t.Fatalf("loadTickets: %v", err)
	}

	m.data = data
	m.loading = false
	m.width = 100
	m.height = 20
	m.expanded["epic-1"] = true
	m.resize()
	m.rebuildVisible("")
	m.previewVP.SetContent(strings.Repeat("preview\n", 40))

	view := m.View()
	if got := lipgloss.Height(view); got > m.height {
		t.Fatalf("view height = %d, want <= %d\n%s", got, m.height, view)
	}
}
