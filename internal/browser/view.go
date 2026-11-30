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

type palette struct{ name, accent, foreground, background string }

var themes = []palette{
	{"Terminal", "6", "", ""},
	{"Midnight", "#89b4fa", "#cdd6f4", "#181825"},
	{"Nord", "#88c0d0", "#eceff4", "#2e3440"},
	{"Solarized Light", "#005f87", "#43585f", "#fdf6e3"},
	{"High Contrast", "#ffff00", "#ffffff", "#000000"},
}

func (m *Model) accent(s string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(themes[m.theme].accent)).Render(s)
}
func (m *Model) selected(s string) string {
	return lipgloss.NewStyle().Reverse(true).Bold(true).Render(s)
}
func (m *Model) bodyHeight() int  { return max(1, m.height-8) }
func clip(s string, w int) string { return ansi.Truncate(s, max(1, w), "…") }

func (m *Model) list(w, h int) string {
	lines := []string{m.accent("NODES")}
	if len(m.visible) == 0 {
		label := "No matches · x to clear"
		if m.fetched.IsZero() {
			label = "Waiting for inventory"
		}
		return strings.Join(append(lines, label), "\n")
	}
	count := max(1, h-1)
	start := min(max(0, m.cursor-count/2), max(0, len(m.visible)-count))
	for i := start; i < min(start+count, len(m.visible)); i++ {
		r := m.visible[i]
		name := strings.TrimSuffix(r.host, ".ring.nlnog.net")
		line := clip(fmt.Sprintf("  %-3s %s", r.country, name), w)
		if i == m.cursor {
			line = m.selected(">" + strings.TrimPrefix(line, " "))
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
func (m *Model) maxDetailOffset() int { return max(0, len(m.detailLines(m.width))-m.bodyHeight()) }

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
	return []string{"Country   " + c, "State     " + states[m.filters.state], "IPv4      " + ipModes[m.filters.ip[0]], "IPv6      " + ipModes[m.filters.ip[1]]}
}

func (m *Model) View() tea.View {
	w, h := m.width, m.bodyHeight()
	p := themes[m.theme]
	header := m.accent("RINGO") + fmt.Sprintf("  %d/%d nodes · %s · SSH %s", len(m.visible), len(m.rows), p.name, families[m.family])
	if m.ssh.Forward {
		header = m.accent("AGENT FORWARDING ON") + " · " + header
	}
	search := "/ Search"
	if q := m.query.Value(); q != "" {
		search = "/ " + q
	}
	if m.page == "search" {
		search = m.query.View()
	}
	if m.filters != (filters{}) {
		search += "   · filters on"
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
		body = strings.Join(lines, "\n")
		help = "↑↓ field · ←→ value · x clear · Enter/Esc done"
	case m.page == "detail":
		body = m.details(w, h)
		help = "↑↓ scroll · c connect · Esc back"
	case w >= 88:
		left := min(40, w/3)
		body = lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(left).Render(m.list(left, h)), "  ", m.details(w-left-2, h))
	default:
		body = m.list(w, h)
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
	box := lipgloss.NewStyle().Width(w).Height(h).MaxHeight(h)
	content := strings.Join([]string{clip(header, w), clip(source, w), clip(search, w), "", box.Render(body), clip(notice, w), clip(help, w), clip(more, w)}, "\n")
	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = "Ringo · NLNOG RING"
	if p.background != "" {
		view.BackgroundColor = lipgloss.Color(p.background)
		view.ForegroundColor = lipgloss.Color(p.foreground)
	}
	return view
}
