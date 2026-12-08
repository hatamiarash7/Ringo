package browser

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hatamiarash7/Ringo/internal/inventory"
)

func (m *Model) accent(s string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(themes[m.theme].accent)).Render(s)
}
func (m *Model) selected(s string) string {
	p := themes[m.theme]
	style := lipgloss.NewStyle().Bold(true).Reverse(true).Foreground(lipgloss.Color(p.accent))
	if p.background != "" {
		style = style.Background(lipgloss.Color(p.background))
	}
	return style.Render(s)
}

// Four header lines, one search line, two panel borders and three footer lines.
func (m *Model) bodyHeight() int  { return max(1, m.height-10) }
func clip(s string, w int) string { return ansi.Truncate(s, max(1, w), "…") }

// panel receives content-cell dimensions; one cell of padding on each side
// separates text from the border. Clip before styling to avoid implicit wrapping.
func (m *Model) panel(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	lines = lines[:min(h, len(lines))]
	for i, line := range lines {
		lines[i] = clip(line, w)
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(themes[m.theme].border)).Padding(0, 1).Width(w + 4).Height(h + 2).Render(strings.Join(lines, "\n"))
}

func cell(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

func (p palette) healthCell(hasAddress bool, raw string, selected bool) string {
	if !hasAddress {
		return "-"
	}
	var label string
	switch raw {
	case "1":
		label = "up"
	case "0":
		label = "down"
	default:
		return "—"
	}
	if selected {
		return label
	}
	return p.status(label, raw)
}

func (m *Model) list(w, h int) string {
	p := themes[m.theme]
	// Drop optional columns before sacrificing the hostname on small screens.
	showState, showASN := w >= 42, w >= 60
	hostWidth := w - 6
	if showState {
		hostWidth -= 20
	}
	if showASN {
		hostWidth -= 12
	}
	format := func(marker, host, country, state, v4, v6, asn string) string {
		line := marker + " " + cell(host, hostWidth) + "  " + cell(country, 2)
		if showState {
			line += "  " + cell(state, 8) + " " + cell(v4, 4) + " " + cell(v6, 4)
		}
		if showASN {
			line += "  " + cell(asn, 10)
		}
		return line
	}
	position := 0
	if len(m.visible) > 0 {
		position = m.cursor + 1
	}
	lines := []string{
		m.accent(fmt.Sprintf("NODE DIRECTORY   %d / %d", position, len(m.visible))),
		tinted(format(" ", "HOSTNAME", "CC", "STATE", "V4", "V6", "ASN"), p.label),
		tinted(strings.Repeat("─", w), p.border),
	}
	if len(m.visible) == 0 {
		label := "No matches · x to clear"
		if m.fetched.IsZero() {
			label = "Waiting for inventory"
		}
		return strings.Join(append(lines, label), "\n")
	}
	count := max(1, h-len(lines))
	start := min(max(0, m.cursor-count/2), max(0, len(m.visible)-count))
	for i := start; i < min(start+count, len(m.visible)); i++ {
		r := m.visible[i]
		name := strings.TrimSuffix(r.host, ".ring.nlnog.net")
		state := detailValue(r.node, "active")
		if state == "Not reported" {
			state = "—"
		}
		country := r.country
		v4 := p.healthCell(r.address[0], r.health[0], i == m.cursor)
		v6 := p.healthCell(r.address[1], r.health[1], i == m.cursor)
		if i != m.cursor {
			country = tinted(country, p.label)
			if showState {
				state = p.status(state, r.node.Text("active"))
			}
		}
		line := format(" ", name, country, state, v4, v6, r.node.Text("asn"))
		if i == m.cursor {
			line = m.selected("▸" + strings.TrimPrefix(line, " "))
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

var nodeKeys = []string{"hostname", "id", "active", "alive_ipv4", "alive_ipv6"}
var organizationKeys = []string{"ipv4", "ipv6", "participant", "asn", "organization"}
var locationKeys = []string{"countrycode", "statecode", "city", "datacenter", "geo"}

func detailValue(n inventory.Node, key string) string {
	v := n.Text(key)
	if v == "" {
		return "Not reported"
	}
	switch key {
	case "active":
		if v == "1" {
			return "Active"
		}
		if v == "0" {
			return "Inactive"
		}
	case "alive_ipv4", "alive_ipv6":
		if v == "1" {
			return "Reported online"
		}
		if v == "0" {
			return "Reported offline"
		}
	case "countrycode":
		return v + " · " + inventory.Country(v)
	}
	return v
}

type detailField struct{ label, value string }

func (m *Model) sectionLines(title string, fields []detailField, width int) []string {
	labelWidth := 0
	for _, field := range fields {
		labelWidth = max(labelWidth, lipgloss.Width(field.label))
	}
	labelWidth = min(labelWidth, width-1)
	lines := []string{m.accent(title)}
	for _, field := range fields {
		padding := strings.Repeat(" ", max(1, labelWidth-lipgloss.Width(field.label)+1))
		line := tinted(field.label, themes[m.theme].label) + padding + field.value
		lines = append(lines, strings.Split(ansi.Hardwrap(line, max(1, width), true), "\n")...)
	}
	return lines
}

var detailLabels = map[string]string{
	"hostname": "Hostname", "id": "ID", "active": "Active", "alive_ipv4": "IPv4 health", "alive_ipv6": "IPv6 health",
	"countrycode": "Country code", "statecode": "State code", "city": "City", "datacenter": "Datacenter", "geo": "Geo",
}

func (m *Model) detailLines(w int) []string {
	p := themes[m.theme]
	if len(m.visible) == 0 {
		return []string{m.accent("NODE DETAILS")}
	}
	r := m.visible[m.cursor]
	n := r.node
	field := func(k string) detailField {
		label, known := detailLabels[k]
		if !known {
			label = strings.Map(func(r rune) rune {
				if r < ' ' || r > 126 {
					return '_'
				}
				return r
			}, k)
			if label != "" {
				label = strings.ToUpper(label[:1]) + label[1:]
			}
		}
		value := detailValue(n, k)
		switch k {
		case "active", "alive_ipv4", "alive_ipv6":
			value = p.status(value, n.Text(k))
		}
		return detailField{label, value}
	}
	var nodeFields []detailField
	for _, key := range nodeKeys {
		nodeFields = append(nodeFields, field(key))
	}
	var extra []string
	for key := range n {
		if !slices.Contains(nodeKeys, key) && !slices.Contains(organizationKeys, key) && !slices.Contains(locationKeys, key) {
			extra = append(extra, key)
		}
	}
	slices.Sort(extra)
	for _, key := range extra {
		nodeFields = append(nodeFields, field(key))
	}
	var locationFields []detailField
	for _, key := range locationKeys {
		locationFields = append(locationFields, field(key))
	}
	lines := m.sectionLines("NODE DETAILS", nodeFields, w)
	lines = append(lines, "")
	lines = append(lines, m.sectionLines("ORGANIZATION", organizationFields(r), w)...)
	lines = append(lines, "")
	lines = append(lines, m.sectionLines("LOCATION", locationFields, w)...)
	return lines
}
func (m *Model) maxDetailOffset() int {
	return max(0, len(m.detailLines(max(1, m.width-4)))-m.bodyHeight())
}

func (m *Model) details(w, h int) string {
	lines := m.detailLines(w)
	start := min(m.detailOffset, max(0, len(lines)-h))
	return strings.Join(lines[start:min(start+h, len(lines))], "\n")
}

func (m *Model) filterValues() []string {
	c := m.filters.country
	if c == "" {
		c = "Any"
	} else {
		c += " · " + inventory.Country(c)
	}
	if m.countryPrefix != "" {
		hint := m.countryPrefix
		if !countryMatches(m.filters.country, strings.ToLower(m.countryPrefix)) {
			hint = "No match: " + hint
		}
		c = "[" + hint + "]  " + c
	}
	return []string{"Country   " + c, "State     " + states[m.filters.state], "IPv4      " + ipModes[m.filters.ip[0]], "IPv6      " + ipModes[m.filters.ip[1]]}
}

func (m *Model) View() tea.View {
	w, h := max(1, m.width), m.bodyHeight()
	p := themes[m.theme]
	view := tea.NewView("")
	view.AltScreen = true
	view.WindowTitle = "Ringo · NLNOG RING"
	if p.background != "" {
		view.BackgroundColor = lipgloss.Color(p.background)
		view.ForegroundColor = lipgloss.Color(p.foreground)
	}
	if w < 28 || m.height < 15 {
		view.Content = clip("Ringo · resize to 28×15", w)
		return view
	}
	inner := w - 4
	forward := "Agent: off"
	if m.ssh.Forward {
		forward = "Agent: forwarded"
	}
	header := m.accent("RINGO") + "  " + tinted(forward, p.label) + fmt.Sprintf("   ·   SSH %s   ·   %s   ·   %d/%d nodes", families[m.family], tinted(p.name, p.accent), len(m.visible), len(m.rows))
	search := "/ Search nodes…"
	if q := m.query.Value(); q != "" {
		search = "/ " + q
	}
	if m.page == "search" {
		search = m.query.View()
	}
	if m.filters != (filters{}) {
		search = m.accent("FILTERED") + "   " + search
	}
	var body string
	help := "↑↓ move · Enter details · / search · f filters · c connect"
	more := "a SSH family · t theme · r refresh · x reset · q quit"
	switch {
	case m.page == "filters":
		lines := []string{m.accent("FILTERS")}
		for i, v := range m.filterValues() {
			v = "  " + v
			if i == m.filterIndex {
				v = m.selected(">" + v[1:])
			}
			lines = append(lines, v)
		}
		body = m.panel(strings.Join(lines, "\n"), inner, h)
		help = "↑↓ field · ←→ value · x clear · Enter/Esc done"
		more = "q quit"
		if m.filterIndex == 0 {
			help = "Type country code or name · Backspace edits · ←→ browse"
			more = "↑↓ field · Enter/Esc done · Ctrl+C quit"
		}
	case m.page == "detail":
		body = m.panel(m.details(inner, h), inner, h)
		help = "↑↓ scroll · c connect · Esc back"
	case w >= 96:
		left := w*56/100 - 4
		right := w - left - 8
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.panel(m.list(left, h), left, h), m.panel(m.details(right, h), right, h))
	default:
		body = m.panel(m.list(inner, h), inner, h)
	}
	if m.page == "search" {
		help = "Type to search · Enter/Esc return to results"
	}
	sourceColor := p.good
	switch {
	case m.loadErr != "" && m.fetched.IsZero():
		sourceColor = p.bad
	case m.loadErr != "" || m.cached:
		sourceColor = p.warning
	case m.loading:
		sourceColor = p.accent
	}
	source := tinted(m.source(), sourceColor)
	notice := m.notice
	if m.loadErr != "" && notice == "" {
		notice = m.loadErr
	}
	notice = strings.Join(strings.Fields(ansi.Strip(notice)), " ")
	if notice == "" {
		notice = "NLNOG RING   /   Node explorer"
	}
	view.Content = strings.Join([]string{m.panel(header+"\n"+source, inner, 2), clip("  "+search, w), body, clip("  "+m.accent(notice), w), clip("  "+help, w), clip("  "+more, w)}, "\n")
	return view
}
