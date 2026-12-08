package browser

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/hatamiarash7/Ringo/internal/asn"
	"github.com/hatamiarash7/Ringo/internal/inventory"
	"github.com/hatamiarash7/Ringo/internal/session"
)

func TestNodeDetailSections(t *testing.T) {
	db := asn.Open("../asn/testdata/GeoLite2-ASN-Test.mmdb")
	t.Cleanup(db.Close)
	m := New(t.Context(), &session.Session{}, "", "", db)
	var node inventory.Node
	if err := json.Unmarshal([]byte(`{"hostname":"example.ring.nlnog.net","id":27,"active":1,"alive_ipv4":1,"alive_ipv6":0,"ipv4":"1.0.0.1","ipv6":"2001:db8::1","asn":15169,"participant":430,"organization":"Google Inc.","city":"Amsterdam","extra":"custom value"}`), &node); err != nil {
		t.Fatal(err)
	}
	m.install(inventory.Snapshot{Nodes: []inventory.Node{node}})
	m.width, m.height = 160, 48 // Show every detail without scrolling in either view.
	row := func(width int, label, value string) string { return fmt.Sprintf("%-*s %s", width, label, value) }
	want := []string{
		"NODE DETAILS", row(11, "Hostname", "example.ring.nlnog.net"), row(11, "ID", "27"), row(11, "Active", "Active"), row(11, "IPv4 health", "Reported online"), row(11, "IPv6 health", "Reported offline"), row(11, "Extra", "custom value"),
		"", "ORGANIZATION", row(23, "IPv4", "1.0.0.1"), row(23, "IPv6", "2001:db8::1"), row(23, "Registered ASN", "AS15169"), row(23, "Participant ID", "430"), row(23, "Registered organization", "Google Inc."), row(23, "MaxMind ASN", "AS15169"), row(23, "MaxMind organization", "Google Inc."),
		"", "LOCATION", row(12, "Country code", "Not reported"), row(12, "State code", "Not reported"), row(12, "City", "Amsterdam"), row(12, "Datacenter", "Not reported"), row(12, "Geo", "Not reported"),
	}
	for _, page := range []string{"", "detail"} {
		m.page = page
		var got []string
		for _, line := range strings.Split(ansi.Strip(m.View().Content), "\n") {
			// The rightmost panel is the preview on a wide screen or the sole detail panel.
			cells := strings.Split(line, "│")
			if len(cells) < 3 {
				continue
			}
			text := strings.TrimSpace(cells[len(cells)-2])
			if text == "NODE DETAILS" || len(got) > 0 {
				got = append(got, text)
			}
		}
		for len(got) > 0 && got[len(got)-1] == "" {
			got = got[:len(got)-1]
		}
		if !slices.Equal(got, want) {
			t.Errorf("page %q detail fields:\n%s\nwant:\n%s", page, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

func TestAttributionMismatch(t *testing.T) {
	for _, tc := range []struct {
		number       uint32
		name, status string
	}{
		{123, " Example Telecom B.V. ", ""},
		{123, "Example", "Organization mismatch"},
		{456, "Example Telecom BV", "ASN mismatch"},
		{456, "Example", "ASN and organization mismatch"},
		{0, "", ""},
		{123, "", ""},
		{456, "", "ASN mismatch"},
	} {
		got := attributionMismatch(tc.number, tc.name, asn.Record{Number: 123, Organization: "example telecom bv"})
		if got != tc.status {
			t.Errorf("AS%d %q: got %q, want %q", tc.number, tc.name, got, tc.status)
		}
	}
}

func TestOrganizationDetails(t *testing.T) {
	db := asn.Open("../asn/testdata/GeoLite2-ASN-Test.mmdb")
	t.Cleanup(db.Close)
	m := New(t.Context(), &session.Session{}, "", "", db)
	node := inventory.Node{"ipv4": json.RawMessage(`"1.0.0.1"`), "asn": json.RawMessage(`63311`), "participant": json.RawMessage(`430`)}
	snapshot := inventory.Snapshot{Nodes: []inventory.Node{node}}
	m.Update(refreshResult{snapshot: snapshot})
	details := func() string {
		return strings.Join(strings.Fields(ansi.Strip(strings.Join(m.detailLines(80), "\n"))), " ")
	}
	if strings.Contains(details(), "Registered organization") {
		t.Fatal("a participant ID alone should not display a registered organization")
	}
	for _, want := range []string{"ORGANIZATION", "Registered ASN AS63311", "MaxMind ASN AS15169", "MaxMind organization Google Inc.", "Participant ID 430", "Warning ASN mismatch"} {
		if !strings.Contains(details(), want) {
			t.Fatalf("missing %q in details:\n%s", want, details())
		}
	}
	node["asn"] = json.RawMessage(`15169`)
	m.Update(refreshResult{snapshot: snapshot})
	if text := details(); strings.Contains(text, "Status") || strings.Contains(text, "Warning") {
		t.Fatalf("unexpected comparison for matching ASNs and a participant ID:\n%s", text)
	}
	m.query.SetValue("Google")
	m.apply()
	if len(m.visible) != 0 {
		t.Fatal("MaxMind data was included in search")
	}
	m.query.SetValue("")
	node["ipv4"] = json.RawMessage(`"invalid"`)
	m.Update(refreshResult{snapshot: snapshot})
	if !strings.Contains(details(), "Error IPv4 is missing or invalid") || strings.Contains(details(), "Google Inc.") {
		t.Fatalf("stale attribution after refresh:\n%s", details())
	}
}
