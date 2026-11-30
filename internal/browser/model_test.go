package browser

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/hatamiarash7/Ringo/internal/inventory"
	"github.com/hatamiarash7/Ringo/internal/local"
	"github.com/hatamiarash7/Ringo/internal/session"
)

func TestFullscreenLayout(t *testing.T) {
	m := New(t.Context(), &session.Session{Forward: true}, "", "")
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
	m := New(t.Context(), &session.Session{}, cache, filepath.Join(dir, "theme.json"))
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
	other := New(t.Context(), m.ssh, cache, m.config)
	if other.theme != m.theme {
		t.Fatal("theme did not persist")
	}
}
