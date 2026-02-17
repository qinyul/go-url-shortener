package handler

import (
	"net/url"
	"strings"
)

func IsValidURL(input string) bool {
	input = strings.TrimSpace(input)
	u, err := url.Parse(input)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}

	return true
}

func NormalizeURL(input string) string {
	return strings.TrimSuffix(strings.TrimSpace(input), "/")
}

// IsSelfReferencing checks if the URL belongs to our own domain.
func IsSelfReferencing(input string, myHost string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}

	return strings.EqualFold(u.Hostname(), myHost)
}
