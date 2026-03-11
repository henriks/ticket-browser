package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Ticket struct {
	ID       string `yaml:"id"`
	Title    string
	Status   string   `yaml:"status"`
	Type     string   `yaml:"type"`
	Parent   string   `yaml:"parent"`
	Priority *int     `yaml:"priority"`
	Assignee string   `yaml:"assignee"`
	Tags     []string `yaml:"tags"`
	Deps     []string `yaml:"deps"`
	Path     string
	Body     string
}

type TicketSet struct {
	Tickets    map[string]*Ticket
	Roots      []string
	Children   map[string][]string
	Orphans    []string
	TicketsDir string
}

func loadTickets(ticketsDir string) (*TicketSet, error) {
	entries, err := os.ReadDir(ticketsDir)
	if err != nil {
		return nil, err
	}

	tickets := map[string]*Ticket{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		path := filepath.Join(ticketsDir, entry.Name())
		ticket, err := parseTicket(path)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", entry.Name(), err)
		}
		if ticket.ID == "" {
			ticket.ID = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		}
		ticket.Path = path
		if ticket.Status == "" {
			ticket.Status = "open"
		}
		if ticket.Type == "" {
			ticket.Type = "task"
		}
		if ticket.Title == "" {
			ticket.Title = ticket.ID
		}
		tickets[ticket.ID] = ticket
	}

	if len(tickets) == 0 {
		return nil, fmt.Errorf("no tickets found in %s", ticketsDir)
	}

	children := map[string][]string{}
	roots := []string{}
	orphans := []string{}

	for id, ticket := range tickets {
		parent := strings.TrimSpace(ticket.Parent)
		if parent == "" {
			roots = append(roots, id)
			continue
		}
		if _, ok := tickets[parent]; !ok {
			roots = append(roots, id)
			orphans = append(orphans, id)
			continue
		}
		children[parent] = append(children[parent], id)
	}

	sortIDs(roots, tickets)
	sortIDs(orphans, tickets)
	for parent, ids := range children {
		sortIDs(ids, tickets)
		children[parent] = ids
	}

	return &TicketSet{
		Tickets:    tickets,
		Roots:      roots,
		Children:   children,
		Orphans:    orphans,
		TicketsDir: ticketsDir,
	}, nil
}

func parseTicket(path string) (*Ticket, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	body := string(data)
	meta := &Ticket{}

	trimmed := strings.TrimLeft(body, "\ufeff")
	if strings.HasPrefix(trimmed, "---\n") || strings.HasPrefix(trimmed, "---\r\n") {
		frontMatter, rest, err := splitFrontMatter(trimmed)
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal([]byte(frontMatter), meta); err != nil {
			return nil, err
		}
		body = rest
	}

	meta.Body = strings.TrimSpace(body)
	if meta.Title == "" {
		meta.Title = extractTitle(meta.Body)
	}
	meta.Tags = normalizeList(meta.Tags)
	meta.Deps = normalizeList(meta.Deps)

	return meta, nil
}

func splitFrontMatter(content string) (string, string, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	lines := []string{}
	if !scanner.Scan() {
		return "", "", fmt.Errorf("empty file")
	}
	if strings.TrimSpace(scanner.Text()) != "---" {
		return "", content, nil
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			remainder := []string{}
			for scanner.Scan() {
				remainder = append(remainder, scanner.Text())
			}
			if err := scanner.Err(); err != nil {
				return "", "", err
			}
			return strings.Join(lines, "\n"), strings.Join(remainder, "\n"), nil
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return "", "", err
	}
	return "", "", fmt.Errorf("unterminated front matter")
}

func extractTitle(body string) string {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
		}
	}
	return ""
}

func normalizeList(items []string) []string {
	if len(items) == 0 {
		return nil
	}

	normalized := make([]string, 0, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value != "" {
			normalized = append(normalized, value)
		}
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

func sortIDs(ids []string, tickets map[string]*Ticket) {
	sort.Slice(ids, func(i, j int) bool {
		a := tickets[ids[i]]
		b := tickets[ids[j]]
		return ticketLess(a, b)
	})
}

func ticketLess(a, b *Ticket) bool {
	if rankType(a.Type) != rankType(b.Type) {
		return rankType(a.Type) < rankType(b.Type)
	}

	ap := effectivePriority(a.Priority)
	bp := effectivePriority(b.Priority)
	if ap != bp {
		return ap < bp
	}

	if statusRank(a.Status) != statusRank(b.Status) {
		return statusRank(a.Status) < statusRank(b.Status)
	}

	if !strings.EqualFold(a.Title, b.Title) {
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	}

	return a.ID < b.ID
}

func effectivePriority(priority *int) int {
	if priority == nil {
		return 99
	}
	return *priority
}

func rankType(kind string) int {
	switch strings.ToLower(kind) {
	case "epic":
		return 0
	case "feature":
		return 1
	case "bug":
		return 2
	case "task":
		return 3
	case "chore":
		return 4
	default:
		return 5
	}
}

func statusRank(status string) int {
	switch strings.ToLower(status) {
	case "in_progress":
		return 0
	case "open":
		return 1
	case "closed":
		return 2
	default:
		return 3
	}
}
