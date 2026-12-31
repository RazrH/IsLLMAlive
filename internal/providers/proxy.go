package providers

import (
	"net"
	"net/url"
	"strings"
)

func parseWindowsProxyServer(raw, reqScheme string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	reqScheme = strings.ToLower(reqScheme)
	var chosen string
	if strings.Contains(raw, "=") {
		entries := make(map[string]string)
		for part := range strings.SplitSeq(raw, ";") {
			part = strings.TrimSpace(part)
			k, v, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			k = strings.ToLower(strings.TrimSpace(k))
			v = strings.TrimSpace(v)
			if k != "" && v != "" {
				entries[k] = v
			}
		}
		if v := entries[reqScheme]; v != "" {
			chosen = v
		} else if v := entries["http"]; v != "" {
			chosen = v
		} else if v := entries["socks"]; v != "" {
			if !strings.Contains(v, "://") {
				v = "socks5://" + v
			}
			chosen = v
		}
	} else {
		chosen = raw
	}
	if chosen == "" {
		return nil, nil
	}
	if !strings.Contains(chosen, "://") {
		chosen = "http://" + chosen
	}
	u, err := url.Parse(chosen)
	if err != nil || u.Host == "" {
		return nil, err
	}
	return u, nil
}

func shouldBypassWindowsProxy(u *url.URL, override string) bool {
	if u == nil {
		return true
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return true
	}
	hostPort := strings.ToLower(u.Host)
	allowLoopbackProxy := false
	for rule := range strings.SplitSeq(override, ";") {
		if strings.EqualFold(strings.TrimSpace(rule), "<-loopback>") {
			allowLoopbackProxy = true
			break
		}
	}
	if !allowLoopbackProxy && isLoopbackHost(host) {
		return true
	}
	for rule := range strings.SplitSeq(override, ";") {
		rule = strings.ToLower(strings.TrimSpace(rule))
		if rule == "" || rule == "<-loopback>" {
			continue
		}
		if rule == "<local>" {
			if !strings.Contains(host, ".") {
				return true
			}
			continue
		}
		target := host
		if strings.Contains(rule, ":") {
			target = hostPort
		}
		if matchWildcard(rule, target) {
			return true
		}
	}
	return false
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

func matchWildcard(pattern, s string) bool {
	if pattern == "*" {
		return true
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == s
	}
	if !strings.HasPrefix(s, parts[0]) {
		return false
	}
	s = s[len(parts[0]):]
	for _, part := range parts[1 : len(parts)-1] {
		idx := strings.Index(s, part)
		if idx < 0 {
			return false
		}
		s = s[idx+len(part):]
	}
	return strings.HasSuffix(s, parts[len(parts)-1])
}
