// Package urlsafety decides which URLs may be shortened.
//
// It looks at the URL text only. It does not resolve DNS, so a public name
// that points at a private address is accepted; the service never fetches
// target URLs itself.
package urlsafety

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
)

// Reasons a URL is refused.
var (
	ErrInvalid     = errors.New("url is not valid")
	ErrScheme      = errors.New("url must use http or https")
	ErrCredentials = errors.New("url must not contain a username or password")
	ErrPrivateHost = errors.New("url points to a local or private address")
)

// blocked adds ranges that netip's own checks do not cover.
var blocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // IPv4 addresses inside IPv6
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

// Check returns the URL to store, or the reason it is refused.
func Check(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", ErrInvalid
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" { // Parse lowercases it
		return "", ErrScheme
	}
	if parsed.User != nil {
		return "", ErrCredentials
	}
	if err := checkHost(parsed.Hostname()); err != nil {
		return "", err
	}
	return parsed.String(), nil
}

func checkHost(host string) error {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" {
		return ErrInvalid
	}
	if address, err := netip.ParseAddr(host); err == nil {
		return checkAddress(address)
	}

	labels := strings.Split(host, ".")
	for _, label := range labels {
		if !validLabel(label) {
			return ErrInvalid // international names must be sent as punycode
		}
	}
	last := labels[len(labels)-1]
	switch last {
	case "localhost", "local", "internal", "localdomain":
		return ErrPrivateHost
	}
	// Browsers read 2130706433, 0x7f.1 and 127.1 as IPv4 addresses.
	if isNumber(last) {
		return ErrPrivateHost
	}
	if len(labels) == 1 {
		return ErrPrivateHost // a bare name only resolves on a local network
	}
	return nil
}

func checkAddress(address netip.Addr) error {
	address = address.Unmap().WithZone("")
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return ErrPrivateHost
	}
	for _, prefix := range blocked {
		if prefix.Contains(address) {
			return ErrPrivateHost
		}
	}
	return nil
}

func validLabel(label string) bool {
	if label == "" || len(label) > 63 {
		return false
	}
	for _, char := range label {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-' && char != '_' {
			return false
		}
	}
	return true
}

func isNumber(label string) bool {
	if strings.HasPrefix(label, "0x") {
		return true
	}
	return strings.Trim(label, "0123456789") == ""
}
