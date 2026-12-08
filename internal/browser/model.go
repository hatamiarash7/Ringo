package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/hatamiarash7/Ringo/internal/asn"
	"github.com/hatamiarash7/Ringo/internal/inventory"
	"github.com/hatamiarash7/Ringo/internal/local"
	"github.com/hatamiarash7/Ringo/internal/session"
)

type row struct {
	node                             inventory.Node
	id, host, country, state, search string
	address                          [2]bool
	health                           [2]string
	attribution                      asn.Record
	attributionErr                   error
}

func newRow(n inventory.Node) row {
	r := row{node: n, id: n.Text("id"), host: n.Text("hostname"), country: n.Text("countrycode"), state: n.Text("active")}
	fields := []string{r.host, r.country, inventory.Country(r.country), "AS" + n.Text("asn"), n.Text("city"), n.Text("datacenter")}
	for i, family := range []string{"ipv4", "ipv6"} {
		ip := n.Text(family)
		r.address[i] = ip != ""
		r.health[i] = n.Text("alive_" + family)
		fields = append(fields, ip)
	}
	r.search = strings.ToLower(strings.Join(fields, " "))
	return r
}

type filters struct {
	country string
	state   int
	ip      [2]int
}

var states = []string{"Any", "Active", "Inactive"}
var ipModes = []string{"Any", "Has address", "Reported online", "Reported offline"}
var families = []string{"Auto", "IPv4", "IPv6"}

func (f filters) matches(r row) bool {
	if f.country != "" && r.country != f.country {
		return false
	}
	if f.state == 1 && r.state != "1" || f.state == 2 && r.state != "0" {
		return false
	}
	for i, mode := range f.ip {
		switch mode {
		case 1:
			if !r.address[i] {
				return false
			}
		case 2:
			if r.health[i] != "1" {
				return false
			}
		case 3:
			if r.health[i] != "0" {
				return false
			}
		}
	}
	return true
}

type refreshResult struct {
	snapshot     inventory.Snapshot
	err, saveErr error
}
type sessionEnded struct{ err error }

type Model struct {
	ctx                               context.Context
	ssh                               *session.Session
	db                                *asn.Database
	cache, config                     string
	rows, visible                     []row
	countries                         []string
	countryPrefix                     string
	fetched                           time.Time
	loading, cached                   bool
	loadErr, notice                   string
	query                             textinput.Model
	filters                           filters
	page                              string
	cursor, detailOffset, filterIndex int
	family, theme                     int
	width, height                     int
}

func New(ctx context.Context, ssh *session.Session, cache, config string, db *asn.Database) *Model {
	m := &Model{ctx: ctx, ssh: ssh, cache: cache, config: config, db: db, loading: true, width: 80, height: 24, query: textinput.New()}
	m.query.Placeholder = "Hostname, country, city, ASN, IP…"
	m.query.Prompt = "/ "
	m.query.CharLimit = 180
	m.query.SetVirtualCursor(true)
	if s, err := inventory.Load(cache); err == nil {
		m.install(s)
		m.cached = true
	} else if !errors.Is(err, os.ErrNotExist) {
		m.notice = "Could not read cached inventory: " + err.Error()
	}
	if data, err := os.ReadFile(config); err == nil {
		var name string
		if json.Unmarshal(data, &name) == nil {
			for i, t := range themes {
				if t.name == name {
					m.theme = i
				}
			}
		}
	}
	return m
}

func (m *Model) install(s inventory.Snapshot) {
	m.rows = nil
	countries := map[string]bool{}
	m.countries = []string{""}
	for _, n := range s.Nodes {
		r := newRow(n)
		r.attribution, r.attributionErr = m.db.Lookup(n.Text("ipv4"))
		m.rows = append(m.rows, r)
		if r.country != "" && !countries[r.country] {
			m.countries = append(m.countries, r.country)
			countries[r.country] = true
		}
	}
	// Keep an active country filter even when a refresh removes its last node.
	if c := m.filters.country; c != "" && !countries[c] {
		m.countries = append(m.countries, c)
	}
	slices.Sort(m.countries)
	m.fetched = s.Fetched
	if m.countryPrefix != "" {
		m.selectCountryPrefix()
	}
	m.apply()
}

func (m *Model) apply() {
	id := ""
	if len(m.visible) > 0 {
		id = m.visible[m.cursor].id
	}
	m.visible = nil
	m.cursor = 0
	m.detailOffset = 0
	terms := strings.Fields(strings.ToLower(m.query.Value()))
	for _, r := range m.rows {
		if !m.filters.matches(r) {
			continue
		}
		match := true
		for _, t := range terms {
			if !strings.Contains(r.search, t) {
				match = false
				break
			}
		}
		if match {
			if r.id == id {
				m.cursor = len(m.visible)
			}
			m.visible = append(m.visible, r)
		}
	}
}

func (m *Model) Init() tea.Cmd { return m.refresh() }
func (m *Model) refresh() tea.Cmd {
	m.loading = true
	return func() tea.Msg {
		s, err := inventory.Fetch(m.ctx, &http.Client{Timeout: 15 * time.Second}, inventory.Endpoint)
		r := refreshResult{snapshot: s, err: err}
		if err == nil {
			r.saveErr = local.Save(m.cache, s)
		}
		return r
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.query.SetWidth(max(8, msg.Width-6))
	case refreshResult:
		m.loading = false
		if msg.err != nil {
			m.loadErr = msg.err.Error()
			return m, nil
		}
		m.install(msg.snapshot)
		m.cached = false
		m.loadErr = ""
		if msg.saveErr != nil {
			m.notice = "Cannot save offline copy: " + msg.saveErr.Error()
		}
		return m, nil
	case sessionEnded:
		m.notice = "SSH session closed"
		if msg.err != nil {
			m.notice = "SSH: " + msg.err.Error()
		}
		return m, nil
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.page == "filters" && m.filterIndex == 0 && m.editCountryPrefix(key, msg.Text) {
			m.selectCountryPrefix()
			m.apply()
			return m, nil
		}
		if m.page == "search" {
			if key == "enter" || key == "esc" {
				m.query.Blur()
				m.page = ""
				return m, nil
			}
		} else {
			return m, m.key(key)
		}
	}
	if m.page == "search" {
		old := m.query.Value()
		var cmd tea.Cmd
		m.query, cmd = m.query.Update(msg)
		if old != m.query.Value() {
			m.apply()
		}
		return m, cmd
	}
	return m, nil
}

func cycle(i, delta, n int) int { return (i + delta + n) % n }

func (m *Model) editCountryPrefix(key, text string) bool {
	if key == "backspace" {
		_, size := utf8.DecodeLastRuneInString(m.countryPrefix)
		m.countryPrefix = m.countryPrefix[:len(m.countryPrefix)-size]
		return true
	}
	if text == "" || strings.IndexFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && r != ' ' && r != '-'
	}) >= 0 {
		return false
	}
	m.countryPrefix += text
	return true
}

func countryMatches(code, prefix string) bool {
	return code != "" && (strings.HasPrefix(strings.ToLower(code), prefix) || strings.HasPrefix(strings.ToLower(inventory.Country(code)), prefix))
}

func (m *Model) selectCountryPrefix() {
	prefix := strings.ToLower(m.countryPrefix)
	if prefix == "" {
		m.filters.country = ""
		return
	}
	for _, code := range m.countries {
		if strings.EqualFold(code, prefix) {
			m.filters.country = code
			return
		}
	}
	for _, code := range m.countries {
		if countryMatches(code, prefix) {
			m.filters.country = code
			return
		}
	}
	// No match: keep the previous country and its results on screen.
}

func (m *Model) filterKey(key string) {
	switch key {
	case "esc", "enter", "f":
		m.countryPrefix = ""
		m.page = ""
	case "up", "k":
		m.countryPrefix = ""
		m.filterIndex = cycle(m.filterIndex, -1, 4)
	case "down", "j", "tab":
		m.countryPrefix = ""
		m.filterIndex = cycle(m.filterIndex, 1, 4)
	case "left", "h", "right", "l", "space":
		delta := 1
		if key == "left" || key == "h" {
			delta = -1
		}
		switch m.filterIndex {
		case 0:
			m.countryPrefix = ""
			if len(m.countries) > 0 {
				idx := slices.Index(m.countries, m.filters.country)
				m.filters.country = m.countries[cycle(idx, delta, len(m.countries))]
			}
		case 1:
			m.filters.state = cycle(m.filters.state, delta, len(states))
		default:
			i := m.filterIndex - 2
			m.filters.ip[i] = cycle(m.filters.ip[i], delta, len(ipModes))
		}
		m.apply()
	case "x":
		m.filters = filters{}
		m.apply()
	}
}

func (m *Model) key(key string) tea.Cmd {
	if key == "q" {
		return tea.Quit
	}
	if m.page == "filters" {
		m.filterKey(key)
		return nil
	}
	switch key {
	case "esc":
		m.page = ""
		m.detailOffset = 0
	case "/":
		m.page = "search"
		return m.query.Focus()
	case "f":
		m.page = "filters"
	case "enter":
		if len(m.visible) > 0 {
			m.page = "detail"
		}
	case "up", "k", "down", "j", "pgdown", "pgup":
		delta := 1
		if key == "pgdown" || key == "pgup" {
			delta = m.bodyHeight()
		}
		if key == "up" || key == "k" || key == "pgup" {
			delta = -delta
		}
		if m.page == "detail" {
			m.detailOffset = min(max(0, m.detailOffset+delta), m.maxDetailOffset())
		} else {
			m.cursor = max(0, min(len(m.visible)-1, m.cursor+delta))
			m.detailOffset = 0
		}
	case "a":
		m.family = cycle(m.family, 1, len(families))
	case "t":
		m.theme = cycle(m.theme, 1, len(themes))
		if err := local.Save(m.config, themes[m.theme].name); err != nil {
			m.notice = "Cannot save theme: " + err.Error()
		}
	case "r":
		if !m.loading {
			return m.refresh()
		}
	case "c":
		if len(m.visible) > 0 {
			selected := m.visible[m.cursor]
			family := families[m.family]
			cmd, err := m.ssh.Command(selected.host, family)
			if err != nil {
				m.notice = err.Error()
				return nil
			}
			attempt := &connectCommand{cmd, connectionMessage(selected, family, m.ssh.Forward)}
			return tea.Exec(attempt, func(err error) tea.Msg { return sessionEnded{err} })
		}
	case "x":
		m.query.Reset()
		m.filters = filters{}
		m.apply()
	}
	return nil
}

func (m *Model) source() string {
	stamp := m.fetched.Local().Format("2006-01-02 15:04 MST")
	switch {
	case m.loadErr != "" && !m.fetched.IsZero():
		return "Offline data · may be outdated · " + stamp + " · r retry"
	case m.loadErr != "":
		return "Inventory unavailable · r retry"
	case m.cached:
		return "Cached · may be outdated · " + stamp + " · refreshing…"
	case m.loading && m.fetched.IsZero():
		return "Loading RING directory…"
	case m.loading:
		return "Refreshing · " + stamp
	default:
		return fmt.Sprintf("Live snapshot · %s", stamp)
	}
}
