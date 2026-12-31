package providers

import (
	"net/url"
	"testing"
)

func TestParseWindowsProxyServer(t *testing.T) {
	tests := []struct {
		raw, scheme, want string
	}{
		{"127.0.0.1:7897", "https", "http://127.0.0.1:7897"},
		{"http://127.0.0.1:8080", "https", "http://127.0.0.1:8080"},
		{"socks5://127.0.0.1:7898", "https", "socks5://127.0.0.1:7898"},
		{"http=127.0.0.1:8001;https=127.0.0.1:8002", "https", "http://127.0.0.1:8002"},
		{"http=127.0.0.1:8001;https=127.0.0.1:8002", "http", "http://127.0.0.1:8001"},
		{"http=127.0.0.1:8001", "https", "http://127.0.0.1:8001"},
		{"socks=127.0.0.1:1080", "https", "socks5://127.0.0.1:1080"},
		{"", "https", ""},
	}
	for _, tt := range tests {
		got, err := parseWindowsProxyServer(tt.raw, tt.scheme)
		if err != nil {
			t.Fatalf("parseWindowsProxyServer(%q, %q) err = %v", tt.raw, tt.scheme, err)
		}
		gotStr := ""
		if got != nil {
			gotStr = got.String()
		}
		if gotStr != tt.want {
			t.Fatalf("parseWindowsProxyServer(%q, %q) = %q, want %q", tt.raw, tt.scheme, gotStr, tt.want)
		}
	}
}

func TestShouldBypassWindowsProxy(t *testing.T) {
	tests := []struct {
		target, override string
		want             bool
	}{
		{"https://127.0.0.1:12345/status", "", true},
		{"https://localhost/status", "", true},
		{"https://127.0.0.1:12345/status", "<-loopback>", false},
		{"https://intranet/status", "<local>", true},
		{"https://aistudio.google.com/status", "localhost;127.*;10.*;<local>", false},
		{"https://10.0.0.5/status", "localhost;127.*;10.*;<local>", true},
		{"https://api.corp.local/v1", "*.corp.local", true},
		{"https://example.com:8443/v1", "example.com:8443", true},
		{"https://example.com:443/v1", "example.com:8443", false},
	}
	for _, tt := range tests {
		u, err := url.Parse(tt.target)
		if err != nil {
			t.Fatal(err)
		}
		if got := shouldBypassWindowsProxy(u, tt.override); got != tt.want {
			t.Fatalf("shouldBypassWindowsProxy(%q, %q) = %t, want %t", tt.target, tt.override, got, tt.want)
		}
	}
}
