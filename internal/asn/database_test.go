package asn

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// GeoLite2-ASN-Test.mmdb is MaxMind's synthetic fixture from
// github.com/maxmind/MaxMind-DB at 5bffb8c786c4 (see testdata/LICENSE-MIT).
func TestLookup(t *testing.T) {
	db := Open("testdata/GeoLite2-ASN-Test.mmdb")
	t.Cleanup(db.Close)
	for range 2 {
		record, err := db.Lookup("1.0.0.1")
		if err != nil || record != (Record{Number: 15169, Organization: "Google Inc."}) {
			t.Fatalf("lookup: %+v, %v", record, err)
		}
	}
	for ip, reason := range map[string]string{
		"": "missing or invalid", "1.2.3": "missing or invalid", "::1": "missing or invalid",
		"10.0.0.1": "not public", "127.0.0.1": "not public", "169.254.1.1": "not public",
		"8.8.8.8": "no MaxMind record",
	} {
		if _, err := db.Lookup(ip); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("lookup %q: got %v, want %q", ip, err, reason)
		}
	}
	if len(db.cache) != 2 {
		t.Errorf("cached %d database lookups, want 2", len(db.cache))
	}
}

func TestUnavailableDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.mmdb")
	for _, create := range []bool{false, true} {
		if create {
			if err := os.WriteFile(path, []byte("not a database"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		db := Open(path)
		_, err := db.Lookup("1.0.0.1")
		db.Close()
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) {
			t.Fatalf("expected database error with path, got %v", err)
		}
	}
}
