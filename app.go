package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

type paneFocus int

const (
	focusTree paneFocus = iota
	focusPreview
)

func (p paneFocus) String() string {
	switch p {
	case focusTree:
		return "tree"
	case focusPreview:
		return "preview"
	default:
		return "unknown"
	}
}

type visibleNode struct {
	ID    string
	Depth int
}

type model struct {
	ticketsDir string
	data       *TicketSet
	expanded   map[string]bool
	visible    []visibleNode
	selected   int
	focus      paneFocus
	loading    bool

	width     int
	height    int
	leftWidth int

	treeVP       viewport.Model
	previewVP    viewport.Model
	previewCache map[string]string
	previewStyle string
	debug        *debugLogger
	err          error
}

func newModel(ticketsDir, theme string, debug *debugLogger) (*model, error) {
	previewStyle, darkBackground, err := resolveTheme(theme)
	if err != nil {
		return nil, err
	}
	lipgloss.SetHasDarkBackground(darkBackground)

	return &model{
		ticketsDir:   ticketsDir,
		expanded:     map[string]bool{},
		previewCache: map[string]string{},
		previewStyle: previewStyle,
		debug:        debug,
		focus:        focusTree,
		loading:      true,
		treeVP:       viewport.New(0, 0),
		previewVP:    viewport.New(0, 0),
	}, nil
}

func (m *model) Init() tea.Cmd {
	return m.reload()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.debug.LogWindow(m.width, m.height)
		m.resize()
		return m, m.requestPreview()
	case tea.KeyMsg:
		m.debug.LogKey(msg, m.focus, m.selectedID())
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab", "ctrl+i":
			if m.focus == focusTree {
				m.focus = focusPreview
			} else {
				m.focus = focusTree
			}
			m.debug.LogState("toggle-focus", m.focus, m.selectedID())
			return m, nil
		case "r":
			return m, m.reload()
		}

		if m.focus == focusTree {
			return m.updateTree(msg)
		}
		return m.updatePreviewPane(msg)
	case reloadMsg:
		m.applyReload(msg)
		return m, m.requestPreview()
	case previewRenderedMsg:
		m.applyPreview(msg)
		return m, nil
	case errMsg:
		m.err = msg
		m.loading = false
		return m, nil
	}

	return m, nil
}

func (m *model) View() string {
	if m.width == 0 || m.height == 0 {
		return "loading..."
	}

	if m.loading {
		return fmt.Sprintf("Loading tickets from %s...", m.ticketsDir)
	}

	if m.width < 60 || m.height < 12 {
		return "window too small"
	}

	leftStyle, rightStyle := m.paneStyles()
	left := leftStyle.Render(m.treeVP.View())
	right := rightStyle.Render(m.previewVP.View())
	panes := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	help := m.helpView()
	if m.err != nil {
		help = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Render(m.err.Error())
	}

	return lipgloss.JoinVertical(lipgloss.Left, panes, help)
}

func (m *model) updateTree(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}
	case "down", "j":
		if m.selected < len(m.visible)-1 {
			m.selected++
		}
	case "home", "g":
		m.selected = 0
	case "end", "G":
		if len(m.visible) > 0 {
			m.selected = len(m.visible) - 1
		}
	case "right", "l", "enter", " ":
		node := m.currentNode()
		if node == nil {
			return m, nil
		}
		if len(m.data.Children[node.ID]) > 0 {
			m.expanded[node.ID] = true
		}
	case "left", "h":
		node := m.currentNode()
		if node == nil {
			return m, nil
		}
		if m.expanded[node.ID] && len(m.data.Children[node.ID]) > 0 && !m.isRoot(node.ID) {
			m.expanded[node.ID] = false
		} else if parent := m.data.Tickets[node.ID].Parent; parent != "" {
			m.selectID(parent)
		}
	}

	m.rebuildVisible(m.selectedID())
	m.debug.LogState("tree-update", m.focus, m.selectedID())
	return m, m.requestPreview()
}

func (m *model) updatePreviewPane(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.previewVP.LineUp(1)
	case "down", "j":
		m.previewVP.LineDown(1)
	case "pgup", "b", "u":
		m.previewVP.HalfViewUp()
	case "pgdown", "f", "d":
		m.previewVP.HalfViewDown()
	case "home", "g":
		m.previewVP.GotoTop()
	case "end", "G":
		m.previewVP.GotoBottom()
	}
	m.debug.LogState("preview-update", m.focus, m.selectedID())
	return m, nil
}

func (m *model) resize() {
	helpHeight := 1
	paneHeight := m.height - helpHeight
	if paneHeight < 3 {
		paneHeight = 3
	}

	m.leftWidth = maxInt(28, m.width*2/5)
	if m.leftWidth > m.width-24 {
		m.leftWidth = m.width / 2
	}
	rightWidth := m.width - m.leftWidth

	leftStyle, rightStyle := m.paneStyles()
	m.treeVP.Width = maxInt(1, m.leftWidth-leftStyle.GetHorizontalFrameSize())
	m.treeVP.Height = maxInt(1, paneHeight-leftStyle.GetVerticalFrameSize())
	m.previewVP.Width = maxInt(1, rightWidth-rightStyle.GetHorizontalFrameSize())
	m.previewVP.Height = maxInt(1, paneHeight-rightStyle.GetVerticalFrameSize())

	m.refreshTree()
}

func (m *model) paneStyles() (lipgloss.Style, lipgloss.Style) {
	base := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)

	treeBorder := lipgloss.Color("241")
	previewBorder := lipgloss.Color("241")
	if m.focus == focusTree {
		treeBorder = lipgloss.Color("69")
	} else {
		previewBorder = lipgloss.Color("69")
	}

	left := base.
		Width(m.leftWidth).
		Height(maxInt(3, m.height-1)).
		BorderForeground(treeBorder)
	right := base.
		Width(maxInt(20, m.width-m.leftWidth)).
		Height(maxInt(3, m.height-1)).
		BorderForeground(previewBorder)
	return left, right
}

func (m *model) helpView() string {
	leftMode := "tree"
	if m.focus == focusPreview {
		leftMode = "preview"
	}
	ticket := m.selectedTicket()
	suffix := ""
	if ticket != nil {
		suffix = fmt.Sprintf("  %s  %s", ticket.ID, ticket.Path)
	}
	help := "tab switch pane  j/k move  h/l collapse-expand  u/d page preview  r refresh  q quit"
	return truncate(help+"  focus:"+leftMode+suffix, m.width)
}

func (m *model) rebuildVisible(preferredID string) {
	if preferredID == "" {
		preferredID = m.selectedID()
	}

	visible := make([]visibleNode, 0, len(m.data.Tickets))
	var walk func(id string, depth int)
	walk = func(id string, depth int) {
		visible = append(visible, visibleNode{ID: id, Depth: depth})
		if !m.expanded[id] {
			return
		}
		for _, child := range m.data.Children[id] {
			walk(child, depth+1)
		}
	}

	for _, root := range m.data.Roots {
		walk(root, 0)
	}

	m.visible = visible
	if len(m.visible) == 0 {
		m.selected = 0
		return
	}

	if preferredID != "" {
		for idx, node := range m.visible {
			if node.ID == preferredID {
				m.selected = idx
				m.refreshTree()
				return
			}
		}
	}

	if m.selected >= len(m.visible) {
		m.selected = len(m.visible) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	m.refreshTree()
}

func (m *model) refreshTree() {
	if m.treeVP.Width == 0 || m.data == nil {
		return
	}

	lines := make([]string, 0, len(m.visible))
	for idx, node := range m.visible {
		lines = append(lines, m.renderTreeLine(node, idx == m.selected))
	}
	m.treeVP.SetContent(strings.Join(lines, "\n"))
	m.ensureTreeSelectionVisible()
}

func (m *model) renderTreeLine(node visibleNode, selected bool) string {
	ticket := m.data.Tickets[node.ID]
	icon := "•"
	if len(m.data.Children[node.ID]) > 0 {
		if m.expanded[node.ID] {
			icon = "▼"
		} else {
			icon = "▶"
		}
	}

	meta := strings.ToUpper(ticket.Status)
	if ticket.Priority != nil {
		meta = fmt.Sprintf("%s p%d", meta, *ticket.Priority)
	}
	line := fmt.Sprintf("%s%s %s [%s]", strings.Repeat("  ", node.Depth), icon, ticket.Title, meta)
	line = truncate(line, m.treeVP.Width)
	if selected {
		style := lipgloss.NewStyle().
			Width(m.treeVP.Width).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62"))
		return style.Render(padRight(line, m.treeVP.Width))
	}

	style := lipgloss.NewStyle().Width(m.treeVP.Width)
	if ticket.Status == "closed" {
		style = style.Foreground(lipgloss.Color("244"))
	}
	if strings.EqualFold(ticket.Type, "epic") {
		style = style.Bold(true)
	}
	return style.Render(padRight(line, m.treeVP.Width))
}

func (m *model) previewMarkdown(ticket *Ticket) string {
	lines := []string{
		fmt.Sprintf("# %s", ticket.Title),
		"",
		fmt.Sprintf("- ID: `%s`", ticket.ID),
		fmt.Sprintf("- Status: `%s`", ticket.Status),
		fmt.Sprintf("- Type: `%s`", ticket.Type),
	}

	if ticket.Priority != nil {
		lines = append(lines, fmt.Sprintf("- Priority: `%d`", *ticket.Priority))
	}
	if ticket.Parent != "" {
		lines = append(lines, fmt.Sprintf("- Parent: `%s`", ticket.Parent))
	}
	if ticket.Assignee != "" {
		lines = append(lines, fmt.Sprintf("- Assignee: `%s`", ticket.Assignee))
	}
	if len(ticket.Tags) > 0 {
		lines = append(lines, fmt.Sprintf("- Tags: `%s`", strings.Join(ticket.Tags, "`, `")))
	}
	if len(ticket.Deps) > 0 {
		lines = append(lines, fmt.Sprintf("- Deps: `%s`", strings.Join(ticket.Deps, "`, `")))
	}

	lines = append(lines, "", "---", "")
	if ticket.Body == "" {
		lines = append(lines, "_No body content_")
	} else {
		lines = append(lines, ticket.Body)
	}
	return strings.Join(lines, "\n")
}

func (m *model) currentNode() *visibleNode {
	if len(m.visible) == 0 || m.selected < 0 || m.selected >= len(m.visible) {
		return nil
	}
	node := m.visible[m.selected]
	return &node
}

func (m *model) selectedTicket() *Ticket {
	if m.data == nil {
		return nil
	}
	node := m.currentNode()
	if node == nil {
		return nil
	}
	return m.data.Tickets[node.ID]
}

func (m *model) selectedID() string {
	node := m.currentNode()
	if node == nil {
		return ""
	}
	return node.ID
}

func (m *model) selectID(id string) {
	for idx, node := range m.visible {
		if node.ID == id {
			m.selected = idx
			return
		}
	}
}

func (m *model) isRoot(id string) bool {
	for _, root := range m.data.Roots {
		if root == id {
			return true
		}
	}
	return false
}

func (m *model) ensureTreeSelectionVisible() {
	if m.treeVP.Height == 0 {
		return
	}

	if m.selected < m.treeVP.YOffset {
		m.treeVP.SetYOffset(m.selected)
		return
	}
	bottom := m.treeVP.YOffset + m.treeVP.Height - 1
	if m.selected > bottom {
		m.treeVP.SetYOffset(m.selected - m.treeVP.Height + 1)
	}
}

type reloadMsg struct {
	data *TicketSet
}

type previewRenderedMsg struct {
	ticketID string
	width    int
	content  string
}

type errMsg error

func (m *model) reload() tea.Cmd {
	dir := m.ticketsDir
	return func() tea.Msg {
		data, err := loadTickets(dir)
		if err != nil {
			return errMsg(err)
		}
		return reloadMsg{data: data}
	}
}

func (m *model) applyReload(msg reloadMsg) {
	selectedID := m.selectedID()
	m.data = msg.data
	m.err = nil
	m.loading = false

	nextExpanded := map[string]bool{}
	for _, root := range m.data.Roots {
		nextExpanded[root] = true
	}
	for id, open := range m.expanded {
		if open {
			if _, ok := m.data.Tickets[id]; ok {
				nextExpanded[id] = true
			}
		}
	}
	m.expanded = nextExpanded

	m.rebuildVisible(selectedID)
	if m.previewVP.Width > 0 {
		m.previewVP.SetContent("Rendering preview...")
	}
}

func (m *model) requestPreview() tea.Cmd {
	if m.loading || m.data == nil || m.previewVP.Width == 0 {
		return nil
	}

	ticket := m.selectedTicket()
	if ticket == nil {
		m.previewVP.SetContent("No ticket selected")
		return nil
	}

	key := previewCacheKey(ticket.ID, m.previewVP.Width)
	if content, ok := m.previewCache[key]; ok {
		m.previewVP.SetContent(content)
		m.previewVP.GotoTop()
		return nil
	}

	m.previewVP.SetContent("Rendering preview...")
	copyTicket := *ticket
	width := m.previewVP.Width
	markdown := m.previewMarkdown(&copyTicket)
	return func() tea.Msg {
		renderer, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle(m.previewStyle),
			glamour.WithWordWrap(maxInt(20, width-2)),
		)
		if err != nil {
			return errMsg(err)
		}

		rendered, err := renderer.Render(markdown)
		if err != nil {
			return errMsg(err)
		}

		return previewRenderedMsg{
			ticketID: copyTicket.ID,
			width:    width,
			content:  strings.TrimRight(rendered, "\n"),
		}
	}
}

func (m *model) applyPreview(msg previewRenderedMsg) {
	key := previewCacheKey(msg.ticketID, msg.width)
	m.previewCache[key] = msg.content

	current := m.selectedTicket()
	if current == nil {
		return
	}
	if key != previewCacheKey(current.ID, m.previewVP.Width) {
		return
	}

	m.previewVP.SetContent(msg.content)
	m.previewVP.GotoTop()
}

func previewCacheKey(ticketID string, width int) string {
	return fmt.Sprintf("%s:%d", ticketID, width)
}

func resolveTheme(theme string) (string, bool, error) {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "", "dark":
		return "dark", true, nil
	case "light":
		return "light", false, nil
	default:
		return "", false, fmt.Errorf("invalid theme %q, want dark or light", theme)
	}
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= width {
		return s
	}
	if width == 1 {
		return string(runes[:1])
	}
	return string(runes[:width-1]) + "…"
}

func padRight(s string, width int) string {
	current := lipgloss.Width(s)
	if current >= width {
		return s
	}
	return s + strings.Repeat(" ", width-current)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
