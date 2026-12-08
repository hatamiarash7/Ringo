package browser

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/hatamiarash7/Ringo/internal/asn"
	"github.com/hatamiarash7/Ringo/internal/inventory"
	"github.com/hatamiarash7/Ringo/internal/local"
	"github.com/hatamiarash7/Ringo/internal/session"
)

func TestConnectionAttemptOutput(t *testing.T) {
	node := inventory.Node{
		"hostname": json.RawMessage(`"example.ring.nlnog.net"`),
		"ipv4":     json.RawMessage(`"192.0.2.10"`),
		"ipv6":     json.RawMessage(`"2001:db8::10"`),
	}
	missingSSH := filepath.Join(t.TempDir(), "ssh")
	for _, tc := range []struct {
		family  string
		forward bool
		missing bool
		want    string
	}{
		{"Auto", true, false, "forward mode via Auto (SSH chooses the address)"},
		{"IPv4", true, false, "forward mode via IPv4 (inventory IP: 192.0.2.10)"},
		{"IPv6", false, false, "no-forward mode via IPv6 (inventory IP: 2001:db8::10)"},
		{"IPv6", false, true, "no-forward mode via IPv6 (inventory IP unavailable)"},
	} {
		selected := newRow(node)
		if tc.missing {
			selected = newRow(inventory.Node{"hostname": node["hostname"], "ipv4": node["ipv4"]})
		}
		msg := connectionMessage(selected, tc.family, tc.forward)
		cmd := connectCommand{exec.Command(missingSSH), msg}
		var stdout strings.Builder
		cmd.SetStdout(&stdout)
		if err := cmd.Run(); err == nil {
			t.Fatal("expected missing SSH executable to fail")
		}
		if want := "\nConnecting to node example.ring.nlnog.net in " + tc.want + "\n"; stdout.String() != want {
			t.Fatalf("got %q, want %q", stdout.String(), want)
		}
	}
}

func TestDirectoryHealthWithoutAddress(t *testing.T) {
	var nodes []inventory.Node
	err := json.Unmarshal([]byte(`[
		{"hostname":"byteark01.ring.nlnog.net","ipv4":null,"alive_ipv4":0,"ipv6":"2001:db8::1","alive_ipv6":1},
		{"hostname":"v4only.ring.nlnog.net","ipv4":"192.0.2.1","alive_ipv4":0,"alive_ipv6":0}
	]`), &nodes)
	if err != nil {
		t.Fatal(err)
	}
	m := &Model{visible: []row{newRow(nodes[0]), newRow(nodes[1])}}
	lines := strings.Split(ansi.Strip(m.list(58, 10)), "\n")
	for i, want := range []string{"- up", "down -"} {
		fields := strings.Fields(lines[3+i])
		if got := strings.Join(fields[len(fields)-2:], " "); got != want {
			t.Errorf("%s: got V4/V6 %q, want %q", nodes[i].Text("hostname"), got, want)
		}
	}
}

func TestFullscreenLayout(t *testing.T) {
	m := New(t.Context(), &session.Session{Forward: true}, "", "", asn.Open(""))
	for _, size := range [][2]int{{28, 15}, {80, 24}, {96, 20}, {132, 42}} {
		m.width, m.height = size[0], size[1]
		for _, page := range []string{"", "detail", "filters", "search"} {
			m.page = page
			v := m.View()
			w, h := lipgloss.Size(v.Content)
			if !v.AltScreen || w != m.width || h != m.height || !strings.Contains(v.Content, "Agent: forwarded") {
				t.Fatalf("page %q at %v rendered %dx%d:\n%s", page, size, w, h, v.Content)
			}
		}
	}
}

func TestThemeCycleRestoresEachPalette(t *testing.T) {
	config := filepath.Join(t.TempDir(), "theme.json")
	m := New(t.Context(), &session.Session{}, "", config, asn.Open(""))
	for step := 1; step <= len(themes); step++ {
		m.key("t")
		want := step % len(themes)
		restored := New(t.Context(), m.ssh, "", config, m.db)
		if m.theme != want || restored.theme != want {
			t.Fatalf("expected %q; selected %q, restored %q", themes[want].name, themes[m.theme].name, themes[restored.theme].name)
		}
		if !strings.Contains(restored.View().Content, themes[m.theme].name) {
			t.Fatalf("header missing restored theme %q", themes[m.theme].name)
		}
	}
}

func TestCountryTypeAhead(t *testing.T) {
	m := &Model{page: "filters", countries: []string{"", "AE", "AT", "AU", "DE", "FR", "QA", "US"}}
	press := func(code rune, text string) {
		t.Helper()
		_, cmd := m.Update(tea.KeyPressMsg{Code: code, Text: text})
		if cmd != nil {
			t.Fatalf("unexpected command for %q", text)
		}
	}
	typeText := func(s string) {
		for _, r := range s {
			press(r, string(r))
		}
	}
	check := func(prefix, country string) {
		t.Helper()
		if m.countryPrefix != prefix || m.filters.country != country {
			t.Fatalf("got prefix %q, country %q; want %q, %q", m.countryPrefix, m.filters.country, prefix, country)
		}
	}
	typeText("U")
	check("U", "AE")
	typeText("s")
	check("Us", "US")
	typeText("x")
	check("Usx", "US")
	if !strings.Contains(m.filterValues()[0], "No match: Usx") {
		t.Fatal(m.filterValues())
	}
	press(tea.KeyBackspace, "")
	check("Us", "US")
	press(tea.KeyLeft, "")
	check("", "QA")
	typeText("ger")
	check("ger", "DE")
	press(tea.KeyDown, "")
	check("", "DE")
	press(tea.KeyUp, "")
	typeText("au")
	check("au", "AU") // Austria (AT) also starts with Au.
	press(tea.KeyBackspace, "")
	press(tea.KeyBackspace, "")
	check("", "")
	typeText("f")
	check("f", "FR")
	press(tea.KeyRight, "")
	check("", "QA")
	typeText("q")
	check("q", "QA")
	press(tea.KeyEnter, "")
	check("", "QA")
	if m.page != "" {
		t.Fatal("Enter did not close Filters")
	}
}

func TestOfflineBrowseAndRecovery(t *testing.T) {
	var nodes []inventory.Node
	err := json.Unmarshal([]byte(`[{"id":1,"hostname":"a.ring.nlnog.net"},{"id":2,"hostname":"msu01.ring.nlnog.net","city":"Moscow","asn":2848,"countrycode":"RU","active":1,"ipv6":"2001:db8::1","alive_ipv6":0,"extra":"future field"}]`), &nodes)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cache := filepath.Join(dir, "nodes.json")
	s := inventory.Snapshot{Fetched: time.Now(), Nodes: nodes}
	if err := local.Save(cache, s); err != nil {
		t.Fatal(err)
	}
	m := New(t.Context(), &session.Session{}, cache, filepath.Join(dir, "theme.json"), asn.Open(""))
	if !strings.Contains(m.source(), "Cached") {
		t.Fatal(m.source())
	}
	m.key("down")
	m.Update(refreshResult{err: errors.New("timeout")})
	if m.visible[m.cursor].id != "2" || !strings.Contains(m.View().Content, "may be outdated") {
		t.Fatal("failed refresh discarded selection or warning")
	}
	m.query.SetValue("russia AS2848")
	m.filters = filters{country: "RU", state: 1, ip: [2]int{0, 1}}
	m.apply()
	if len(m.visible) != 1 {
		t.Fatal("combined search failed")
	}
	m.filters.ip[1] = 2
	m.apply()
	if len(m.visible) != 0 {
		t.Fatal("address mistaken for online")
	}
	m.filters.ip[1] = 3
	m.apply()
	m.key("enter")
	if !strings.Contains(strings.Join(m.detailLines(80), "\n"), "future field") {
		t.Fatal("unknown API field omitted")
	}
	m.Update(refreshResult{snapshot: s})
	if m.visible[m.cursor].id != "2" || !strings.Contains(m.source(), "Live snapshot") {
		t.Fatal("refresh did not recover")
	}
	m.key("t")
	other := New(t.Context(), m.ssh, cache, m.config, m.db)
	if other.theme != m.theme {
		t.Fatal("theme did not persist")
	}
}
