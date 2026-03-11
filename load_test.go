package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLoadTicketsBuildsTree(t *testing.T) {
	dir := t.TempDir()

	writeTicket(t, dir, "epic-1.md", `---
id: epic-1
type: epic
status: open
priority: 0
---
# Browser

Top-level epic
`)
	writeTicket(t, dir, "task-1.md", `---
id: task-1
parent: epic-1
type: task
status: in_progress
priority: 2
tags: [ui, tui]
---
# Tree pane

Left side
`)
	writeTicket(t, dir, "task-2.md", `---
id: task-2
parent: task-1
type: task
status: open
---
# Preview pane

Right side
`)

	set, err := loadTickets(dir)
	if err != nil {
		t.Fatalf("loadTickets: %v", err)
	}

	if len(set.Roots) != 1 || set.Roots[0] != "epic-1" {
		t.Fatalf("roots = %#v, want [epic-1]", set.Roots)
	}

	children := set.Children["epic-1"]
	if len(children) != 1 || children[0] != "task-1" {
		t.Fatalf("children[epic-1] = %#v, want [task-1]", children)
	}

	if got := set.Tickets["task-1"].Title; got != "Tree pane" {
		t.Fatalf("title = %q, want %q", got, "Tree pane")
	}

	if got := set.Tickets["task-1"].Tags; len(got) != 2 || got[0] != "ui" || got[1] != "tui" {
		t.Fatalf("tags = %#v", got)
	}
}

func TestResolveTicketsDirAcceptsRepoRoot(t *testing.T) {
	root := t.TempDir()
	ticketsDir := filepath.Join(root, ".tickets")
	if err := os.Mkdir(ticketsDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	resolved, err := normalizeTicketsDir(root)
	if err != nil {
		t.Fatalf("normalizeTicketsDir: %v", err)
	}
	if resolved != ticketsDir {
		t.Fatalf("resolved = %q, want %q", resolved, ticketsDir)
	}
}

func TestUpdateTreeMovesSelection(t *testing.T) {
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
	writeTicket(t, dir, "task-2.md", `---
id: task-2
parent: epic-1
---
# Child 2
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
	m.expanded["epic-1"] = true
	m.treeVP.Width = 80
	m.treeVP.Height = 20
	m.previewVP.Width = 80
	m.rebuildVisible("")

	if got := m.selectedID(); got != "epic-1" {
		t.Fatalf("initial selected ID = %q", got)
	}

	_, _ = m.updateTree(keyMsg("down"))
	if got := m.selectedID(); got != "task-1" {
		t.Fatalf("after down selected ID = %q, want task-1", got)
	}

	_, _ = m.updateTree(keyMsg("down"))
	if got := m.selectedID(); got != "task-2" {
		t.Fatalf("after second down selected ID = %q, want task-2", got)
	}
}

func TestUpdateTreeDoesNotCollapseRootOnLeft(t *testing.T) {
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
	m.expanded["epic-1"] = true
	m.treeVP.Width = 80
	m.treeVP.Height = 20
	m.previewVP.Width = 80
	m.rebuildVisible("")

	_, _ = m.updateTree(keyMsg("h"))

	if !m.expanded["epic-1"] {
		t.Fatalf("root node collapsed on h")
	}
	if got := m.selectedID(); got != "epic-1" {
		t.Fatalf("selected ID = %q, want epic-1", got)
	}
}

func keyMsg(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s), Alt: false}
}

func writeTicket(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}
