// Package asn looks up IPv4 network attribution in a local MaxMind database.
package asn

import (
	"errors"
	"fmt"
	"net/netip"

	maxminddb "github.com/oschwald/maxminddb-golang/v2"
)

type Record struct {
	Number       uint32 `maxminddb:"autonomous_system_number"`
	Organization string `maxminddb:"autonomous_system_organization"`
}

type result struct {
	record Record
	err    error
}

type Database struct {
	reader  *maxminddb.Reader
	openErr error
	cache   map[netip.Addr]result
}

// Open retains configuration errors so the browser can show them in node details.
func Open(path string) *Database {
	r, err := maxminddb.Open(path)
	if err != nil {
		return &Database{openErr: fmt.Errorf("cannot open MaxMind database %q: %w", path, err)}
	}
	if kind := r.Metadata.DatabaseType; kind != "GeoLite2-ASN" {
		r.Close()
		return &Database{openErr: fmt.Errorf("expected GeoLite2-ASN at %q, found %q", path, kind)}
	}
	return &Database{reader: r, cache: make(map[netip.Addr]result)}
}

func (db *Database) Close() {
	if db.reader != nil {
		db.reader.Close()
	}
}

// Lookup is called from the browser update loop when installing a snapshot.
func (db *Database) Lookup(ipv4 string) (Record, error) {
	if db.openErr != nil {
		return Record{}, db.openErr
	}
	ip, err := netip.ParseAddr(ipv4)
	if err != nil || !ip.Is4() {
		return Record{}, errors.New("IPv4 is missing or invalid")
	}
	if ip.IsPrivate() || !ip.IsGlobalUnicast() {
		return Record{}, errors.New("IPv4 is not public")
	}
	if entry, ok := db.cache[ip]; ok {
		return entry.record, entry.err
	}
	var entry result
	match := db.reader.Lookup(ip)
	if err := match.Decode(&entry.record); err != nil {
		entry.err = fmt.Errorf("MaxMind lookup failed: %w", err)
	} else if !match.Found() {
		entry.err = errors.New("no MaxMind record for IPv4")
	}
	db.cache[ip] = entry
	return entry.record, entry.err
}
