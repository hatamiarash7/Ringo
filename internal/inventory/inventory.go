// Package inventory reads the public RING directory and its local snapshots.
package inventory

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

const Endpoint = "https://api.ring.nlnog.net/1.0/nodes"

// Node preserves unknown fields so details can follow changes to the API.
type Node map[string]json.RawMessage

func (n Node) Text(key string) string {
	v := n[key]
	if len(v) == 0 || string(v) == "null" {
		return ""
	}
	var s string
	if v[0] != '"' || json.Unmarshal(v, &s) != nil {
		s = string(v)
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s))
}

func Country(code string) string {
	r, err := language.ParseRegion(code)
	if err != nil {
		return code
	}
	return display.English.Regions().Name(r)
}

type Snapshot struct {
	Fetched time.Time `json:"fetched"`
	Nodes   []Node    `json:"nodes"`
}

func (s Snapshot) validate() error {
	if s.Fetched.IsZero() || s.Nodes == nil {
		return errors.New("incomplete inventory")
	}
	seen := make(map[string]bool, len(s.Nodes))
	for _, n := range s.Nodes {
		id := n.Text("id")
		if id == "" || seen[id] || n.Text("hostname") == "" {
			return errors.New("invalid or duplicate node in inventory")
		}
		seen[id] = true
	}
	slices.SortFunc(s.Nodes, func(a, b Node) int { return cmp.Compare(a.Text("hostname"), b.Text("hostname")) })
	return nil
}

func decode(r io.Reader, out any) error {
	const limit = 16 << 20
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return err
	}
	if len(b) > limit {
		return errors.New("inventory exceeds 16 MiB")
	}
	return json.Unmarshal(b, out)
}

func Fetch(ctx context.Context, client *http.Client, url string) (Snapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Snapshot{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Snapshot{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Snapshot{}, fmt.Errorf("RING API: %s", resp.Status)
	}
	var payload struct {
		Info struct {
			Success      int
			ResultCount  *int
			ErrorMessage string
		}
		Results struct{ Nodes []Node }
	}
	if err := decode(resp.Body, &payload); err != nil {
		return Snapshot{}, err
	}
	if payload.Info.Success != 1 {
		return Snapshot{}, fmt.Errorf("RING API error: %q", payload.Info.ErrorMessage)
	}
	if payload.Info.ResultCount == nil || *payload.Info.ResultCount != len(payload.Results.Nodes) {
		return Snapshot{}, errors.New("incomplete RING API response")
	}
	s := Snapshot{time.Now().UTC(), payload.Results.Nodes}
	return s, s.validate()
}

func Load(path string) (Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return Snapshot{}, err
	}
	defer f.Close()
	var s Snapshot
	if err := decode(f, &s); err != nil {
		return Snapshot{}, err
	}
	return s, s.validate()
}
