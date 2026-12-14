package utils

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var (
	urlSchemeRegex = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://`)
	hostnameRegex  = regexp.MustCompile(`^([\p{L}\p{N}]([\p{L}\p{N}\-]*[\p{L}\p{N}])?\.)+[\p{L}]{2,}$`)
	ipv4Regex      = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
)

var ErrInvalidWebsiteURL = errors.New("invalid website url")

// NormalizeWebsiteURL accepts a website typed with or without a protocol
// ("example.com", "www.example.com", "https://example.com/path") and returns
// a canonical http(s) URL. An empty input returns an empty string.
// When no protocol is given, https:// is assumed.
func NormalizeWebsiteURL(raw string) (string, error) {

	raw = strings.TrimSpace(raw)

	if raw == "" {
		return "", nil
	}

	if len(raw) > 2048 || strings.ContainsAny(raw, " \t\r\n") {
		return "", ErrInvalidWebsiteURL
	}

	if strings.HasPrefix(raw, "//") {
		raw = strings.TrimPrefix(raw, "//")
	}

	if !urlSchemeRegex.MatchString(raw) {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)

	if err != nil {
		return "", ErrInvalidWebsiteURL
	}

	scheme := strings.ToLower(u.Scheme)

	if (scheme != "http" && scheme != "https") || u.User != nil {
		return "", ErrInvalidWebsiteURL
	}

	host := strings.ToLower(u.Hostname())

	if !hostnameRegex.MatchString(host) && !ipv4Regex.MatchString(host) {
		return "", ErrInvalidWebsiteURL
	}

	u.Scheme = scheme
	u.Host = strings.ToLower(u.Host)

	return u.String(), nil
}
