package providers

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"isllmalive/internal/config"
	"isllmalive/internal/status"
)

type googleTier uint8

const (
	googleTierAll googleTier = iota
	googleTierPaid
	googleTierFree
)

type googleTarget struct {
	componentID float64 // -1 means page-level (all components)
	tier        googleTier
}

var (
	googlePaidTierTokens = []string{
		"paid",
		"paid tier",
		"paid (critical)",
		"paid tier (critical)",
		"billed",
		"billed tier",
		"billed / paid tier",
		"billed/paid tier",
		"billed / paid tier (critical)",
		"billed/paid tier (critical)",
	}
	googleFreeTierTokens = []string{
		"free",
		"free tier",
		"free (sheddable)",
		"free tier (sheddable)",
	}
	googlePaidPrefixes = []string{"paid ", "paid tier ", "billed ", "billed tier "}
	googleFreePrefixes = []string{"free ", "free tier "}
	googleBaseComps    = []struct {
		name string
		id   float64
	}{
		{"api", 1},
		{"multimodal live api", 2},
		{"google ai studio", 3},
	}
)

func parseGoogleTierToken(s string) (googleTier, bool) {
	for _, tok := range googlePaidTierTokens {
		if s == tok {
			return googleTierPaid, true
		}
	}
	for _, tok := range googleFreeTierTokens {
		if s == tok {
			return googleTierFree, true
		}
	}
	return googleTierAll, false
}

// parseGoogleSelector maps a configured Google selector (component and/or tier)
// to its internal component ID and traffic tier. Matching is exact after
// lowercasing and collapsing whitespace.
func parseGoogleSelector(name string) (googleTarget, bool) {
	s := strings.Join(strings.Fields(strings.ToLower(name)), " ")
	if s == "" {
		return googleTarget{}, false
	}
	if tier, ok := parseGoogleTierToken(s); ok {
		return googleTarget{componentID: -1, tier: tier}, true
	}
	for _, comp := range googleBaseComps {
		if s == comp.name {
			return googleTarget{componentID: comp.id, tier: googleTierAll}, true
		}
		for _, tok := range googlePaidTierTokens {
			if s == comp.name+" ("+tok+")" {
				return googleTarget{componentID: comp.id, tier: googleTierPaid}, true
			}
		}
		for _, tok := range googleFreeTierTokens {
			if s == comp.name+" ("+tok+")" {
				return googleTarget{componentID: comp.id, tier: googleTierFree}, true
			}
		}
		for _, prefix := range googlePaidPrefixes {
			if s == prefix+comp.name {
				return googleTarget{componentID: comp.id, tier: googleTierPaid}, true
			}
		}
		for _, prefix := range googleFreePrefixes {
			if s == prefix+comp.name {
				return googleTarget{componentID: comp.id, tier: googleTierFree}, true
			}
		}
	}
	return googleTarget{}, false
}

var googleStatusURL = "https://aistudio.google.com/status"

type GoogleProvider struct{}

var googleKeyPattern = regexp.MustCompile(`"WIu0Nc"\s*:\s*"([^"]+)"`)
var googleFallbackKeyPattern = regexp.MustCompile(`AIza[0-9A-Za-z-_]+`)

func (p *GoogleProvider) fetchAPIKey(ctx context.Context, client *http.Client) (string, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleStatusURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36")

	resp, err := doRequest(client, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch status page, status: %d", resp.StatusCode)
	}

	body, err := readResponse(resp.Body)
	if err != nil {
		return "", err
	}

	html := string(body)
	matches := googleKeyPattern.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.Clone(matches[1]), nil
	}

	// Fallback to first AIza key
	allKeys := googleFallbackKeyPattern.FindAllString(html, 2)
	if len(allKeys) > 1 {
		return strings.Clone(allKeys[1]), nil
	} else if len(allKeys) > 0 {
		return strings.Clone(allKeys[0]), nil
	}

	return "", fmt.Errorf("API key not found in HTML")
}

func (p *GoogleProvider) Fetch(ctx context.Context, monitor config.MonitorConfig) MonitorResult {
	monitor.Type = "google"
	return fetchStandalone(ctx, monitor)
}

func (p *GoogleProvider) parseData(raw []any, m config.MonitorConfig, b MonitorResult) MonitorResult {
	s, err := decodeGoogleSnapshot(raw)
	if err != nil {
		return incomplete(b, err)
	}
	return s.evaluate(m, b)
}

func parseGoogleIncident(raw any) (googleIncident, error, error) {
	bad := func(reason string) (googleIncident, error, error) {
		return googleIncident{}, nil, fmt.Errorf("%s", reason)
	}
	inc, ok := raw.([]any)
	if !ok || len(inc) < 4 {
		return bad("invalid incident record")
	}
	title, ok := inc[1].(string)
	if !ok || strings.TrimSpace(title) == "" {
		return bad("title missing")
	}
	severity, ok := inc[2].(float64)
	if !ok || (severity != 1 && severity != 2) {
		return bad("unknown severity")
	}
	updates, ok := inc[3].([]any)
	if !ok || len(updates) == 0 {
		return bad("updates missing")
	}
	update, ok := updates[len(updates)-1].([]any)
	if !ok || len(update) == 0 {
		return bad("invalid last update")
	}
	code, ok := update[0].(float64)
	if !ok || (code != 1 && code != 2 && code != 3 && code != 4 && code != 5) {
		return bad("unknown incident state")
	}
	var components []float64
	if len(inc) > 5 {
		if inc[5] == nil {
			if len(inc) == 6 {
				return bad("invalid components")
			}
		} else {
			values, ok := inc[5].([]any)
			if !ok {
				return bad("invalid components")
			}
			components = make([]float64, 0, len(values))
			for _, v := range values {
				c, ok := v.(float64)
				if !ok || c < 1 || c != float64(int64(c)) {
					return bad("invalid component identity")
				}
				components = append(components, c)
			}
		}
	}
	var allTiers, paidTier, freeTier bool
	var tierWarn error
	if len(inc) <= 6 || inc[6] == nil {
		allTiers = true
	} else {
		values, ok := inc[6].([]any)
		if !ok {
			return bad("invalid tiers")
		}
		if len(values) == 0 {
			allTiers = true
		} else {
			for _, v := range values {
				t, ok := v.(float64)
				if !ok || t != float64(int64(t)) {
					return bad("invalid tier identity")
				}
				switch int64(t) {
				case 0, 1:
					allTiers = true
				case 2:
					paidTier = true
				case 3:
					freeTier = true
				default:
					if tierWarn == nil {
						tierWarn = fmt.Errorf("unknown incident tier: %d", int64(t))
					}
				}
			}
		}
	}
	mapped := status.Degraded
	if severity == 2 {
		mapped = status.Outage
	}
	return googleIncident{
		severity:   mapped,
		title:      title,
		components: components,
		resolved:   code == 4,
		allTiers:   allTiers,
		paidTier:   paidTier,
		freeTier:   freeTier,
	}, tierWarn, nil
}
