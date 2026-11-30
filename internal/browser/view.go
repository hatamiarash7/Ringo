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

type palette struct{ name, accent, border, foreground, background string }

var themes = []palette{
	{"Terminal", "6", "4", "", ""},
	{"Midnight", "#89b4fa", "#626d92", "#cdd6f4", "#181825"},
	{"Nord", "#88c0d0", "#697c97", "#eceff4", "#2e3440"},
	{"Solarized Light", "#005f87", "#82938c", "#43585f", "#fdf6e3"},
	{"High Contrast", "#ffff00", "#ffffff", "#ffffff", "#000000"},
}

func (m *Model) accent(s string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(themes[m.theme].accent)).Render(s)
}
func (m *Model) selected(s string) string {
	return lipgloss.NewStyle().Reverse(true).Bold(true).Render(s)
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

func healthLabel(raw string) string {
	switch raw {
	case "1":
		return "up"
	case "0":
		return "down"
	default:
		return "—"
	}
}

func (m *Model) list(w, h int) string {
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
	lines := []string{m.accent(fmt.Sprintf("NODE DIRECTORY   %d / %d", position, len(m.visible))), format(" ", "HOSTNAME", "CC", "STATE", "V4", "V6", "ASN"), strings.Repeat("─", w)}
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
		line := format(" ", name, r.country, state, healthLabel(r.health[0]), healthLabel(r.health[1]), r.node.Text("asn"))
		if i == m.cursor {
			line = m.selected("▸" + strings.TrimPrefix(line, " "))
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

var detailKeys = []string{"hostname", "active", "alive_ipv4", "alive_ipv6", "ipv4", "ipv6", "asn", "countrycode", "statecode", "city", "datacenter", "geo", "participant", "id"}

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

func (m *Model) detailLines(w int) []string {
	lines := []string{m.accent("NODE DETAILS")}
	if len(m.visible) == 0 {
		return lines
	}
	n := m.visible[m.cursor].node
	keys := slices.Clone(detailKeys)
	var extra []string
	for key := range n {
		if !slices.Contains(keys, key) {
			extra = append(extra, key)
		}
	}
	slices.Sort(extra)
	keys = append(keys, extra...)
	for _, k := range keys {
		switch k {
		case "ipv4":
			lines = append(lines, m.accent("NETWORK"))
		case "countrycode":
			lines = append(lines, m.accent("LOCATION"))
		case "participant":
			lines = append(lines, m.accent("REGISTRY"))
		}
		label := strings.Map(func(r rune) rune {
			if r < ' ' || r > 126 {
				return '_'
			}
			return r
		}, k)
		line := fmt.Sprintf("%-12s %s", label, detailValue(n, k))
		lines = append(lines, strings.Split(ansi.Hardwrap(line, max(1, w), true), "\n")...)
	}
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
	header := m.accent("RINGO") + "  " + forward + fmt.Sprintf("   ·   SSH %s   ·   %s   ·   %d/%d nodes", families[m.family], p.name, len(m.visible), len(m.rows))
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
	source := m.source()
	if m.loadErr != "" || m.cached {
		source = m.accent(source)
	}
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
