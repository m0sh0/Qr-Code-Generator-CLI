package util

import (
	"net/url"
	"strings"
)

func IsValidWebURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	if u.Host == "" || !strings.Contains(u.Hostname(), ".") {
		return false
	}

	return true
}
