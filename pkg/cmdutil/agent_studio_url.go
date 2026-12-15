package cmdutil

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ParseAgentStudioURL validates a custom Agent Studio endpoint without exposing its contents.
func ParseAgentStudioURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || (u.Scheme != "http" && u.Scheme != "https") || u.RawPath != "" {
		return nil, fmt.Errorf("invalid Agent Studio base URL: use an HTTP(S) URL without credentials, query, or fragment")
	}
	if u.Scheme == "http" {
		ip := net.ParseIP(u.Hostname())
		if u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return nil, fmt.Errorf("agent studio HTTP URLs are limited to localhost")
		}
	}
	return u, nil
}

// RedactCredential removes raw and common encoded forms of a secret from an error.
func RedactCredential(s, key string) string {
	if key == "" {
		return s
	}
	encoded, _ := json.Marshal(key)
	for _, secret := range []string{key, url.QueryEscape(key), url.PathEscape(key), string(encoded[1 : len(encoded)-1])} {
		s = strings.ReplaceAll(s, secret, "[REDACTED]")
	}
	return s
}
