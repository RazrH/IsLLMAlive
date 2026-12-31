//go:build windows

package providers

import (
	"net/http"
	"net/url"

	"golang.org/x/sys/windows/registry"
)

func proxyFunc(req *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(req); u != nil || err != nil {
		return u, err
	}
	enabled, server, override := readWindowsSystemProxy()
	if !enabled || server == "" || shouldBypassWindowsProxy(req.URL, override) {
		return nil, nil
	}
	return parseWindowsProxyServer(server, req.URL.Scheme)
}

func readWindowsSystemProxy() (enabled bool, server, override string) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return false, "", ""
	}
	defer key.Close()
	val, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || val == 0 {
		return false, "", ""
	}
	server, _, err = key.GetStringValue("ProxyServer")
	if err != nil || server == "" {
		return false, "", ""
	}
	override, _, _ = key.GetStringValue("ProxyOverride")
	return true, server, override
}
