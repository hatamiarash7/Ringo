package browser

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/hatamiarash7/Ringo/internal/asn"
)

func organizationKey(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, name)
}

func attributionMismatch(number uint32, name string, observed asn.Record) string {
	registered, maxmind := organizationKey(name), organizationKey(observed.Organization)
	compareASN := number != 0 && observed.Number != 0
	compareName := registered != "" && maxmind != ""
	asnDiff := compareASN && number != observed.Number
	nameDiff := compareName && registered != maxmind
	switch {
	case asnDiff && nameDiff:
		return "ASN and organization mismatch"
	case asnDiff:
		return "ASN mismatch"
	case nameDiff:
		return "Organization mismatch"
	default:
		return ""
	}
}

func organizationFields(r row) []detailField {
	var fields []detailField
	add := func(label, value string) {
		value = strings.TrimSpace(strings.Map(func(c rune) rune {
			if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
				return ' '
			}
			return c
		}, value))
		if value == "" {
			value = "Not reported"
		}
		fields = append(fields, detailField{label, value})
	}
	add("IPv4", r.node.Text("ipv4"))
	add("IPv6", r.node.Text("ipv6"))
	registeredASN := r.node.Text("asn")
	number, err := strconv.ParseUint(strings.TrimPrefix(strings.ToUpper(registeredASN), "AS"), 10, 32)
	if err == nil {
		registeredASN = fmt.Sprintf("AS%d", number)
	} else {
		number = 0
	}
	add("Registered ASN", registeredASN)
	name := r.node.Text("organization")
	participant := r.node.Text("participant")
	if participant != "" && strings.Trim(participant, "0123456789") == "" {
		add("Participant ID", participant)
	} else if name == "" {
		name = participant
	} else if participant != "" && participant != name {
		add("Participant", participant)
	}
	if name != "" {
		add("Registered organization", name)
	}
	if r.attributionErr != nil {
		add("Error", r.attributionErr.Error())
		return fields
	}
	var observedASN string
	if r.attribution.Number != 0 {
		observedASN = fmt.Sprintf("AS%d", r.attribution.Number)
	}
	add("MaxMind ASN", observedASN)
	add("MaxMind organization", r.attribution.Organization)
	if mismatch := attributionMismatch(uint32(number), name, r.attribution); mismatch != "" {
		add("Warning", mismatch)
	}
	return fields
}
