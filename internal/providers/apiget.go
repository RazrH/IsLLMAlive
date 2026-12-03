package providers

import (
	"context"
	"net/url"
	"strings"

	"isllmalive/internal/config"
)

// ApiGetProvider implements a reusable Provider that directly probes a core API endpoint.
// It bypasses aggressive WAFs on status pages by directly checking if the API returns 500/503.
type ApiGetProvider struct{}

// Fetch fetches the current status from the API.
func (p *ApiGetProvider) Fetch(ctx context.Context, monitor config.MonitorConfig) MonitorResult {
	monitor.Type = "apiget"
	return fetchStandalone(ctx, monitor)
}

func apiGetProbeURL(endpoint string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	parsed, err := url.Parse(trimmed)
	if err == nil && parsed.Path != "" && parsed.Path != "/" {
		return trimmed
	}
	return trimmed + "/v1/models"
}
