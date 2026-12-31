package providers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"isllmalive/internal/config"
	"isllmalive/internal/status"
)

func TestGoogleMultipleComponentsUseWorstStatus(t *testing.T) {
	incidents := []any{
		[]any{nil, "API degraded", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(1)}},
		[]any{nil, "Studio outage", float64(2), []any{[]any{float64(1)}}, nil, []any{float64(3)}},
	}
	rawData := []any{[]any{incidents}}

	got := (&GoogleProvider{}).parseData(rawData, config.MonitorConfig{
		Components: []string{"api", "google ai studio", "unsupported"},
	}, MonitorResult{})

	if got.Status != status.Outage {
		t.Fatalf("Status = %s, want Outage", got.Status)
	}
	if len(got.ComponentStatuses) != 3 || got.ComponentStatuses[0].Status != status.Degraded || got.ComponentStatuses[2].Status != status.Unknown {
		t.Fatalf("ComponentStatuses = %#v", got.ComponentStatuses)
	}
	if got.Err == nil {
		t.Fatal("Err is nil, want unsupported component error")
	}
}

func TestGoogleTierIsolationAndAliases(t *testing.T) {
	p := &GoogleProvider{}

	t.Run("free tier only incident isolated from paid", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"inc-free", "API latency spike", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(1)}, []any{float64(3)}},
		}}}
		for _, sel := range []string{"API (Free Tier)", "free api", "Free Tier (SHEDDABLE)", "free", "api", "none"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Degraded || got.Err != nil {
				t.Errorf("sel=%q: got (%s, %v), want (Degraded, nil)", sel, got.Status, got.Err)
			}
			if !strings.Contains(got.Message, "[Free Tier Only]") {
				t.Errorf("sel=%q: message %q missing [Free Tier Only]", sel, got.Message)
			}
		}
		for _, sel := range []string{"API (Paid Tier)", "paid api", "Billed / Paid Tier (CRITICAL)", "paid", "Google AI Studio (Free Tier)"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Normal || got.Err != nil {
				t.Errorf("sel=%q: got (%s, %v), want (Normal, nil)", sel, got.Status, got.Err)
			}
		}
	})

	t.Run("paid tier only incident isolated from free", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"inc-paid", "Live API outage", float64(2), []any{[]any{float64(1)}}, nil, []any{float64(2)}, []any{float64(2)}},
		}}}
		for _, sel := range []string{"Multimodal Live API (Paid Tier)", "paid multimodal live api", "paid", "multimodal live api", "none"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Outage || got.Err != nil {
				t.Errorf("sel=%q: got (%s, %v), want (Outage, nil)", sel, got.Status, got.Err)
			}
			if !strings.Contains(got.Message, "[Paid Tier Only]") {
				t.Errorf("sel=%q: message %q missing [Paid Tier Only]", sel, got.Message)
			}
		}
		for _, sel := range []string{"Multimodal Live API (Free Tier)", "free multimodal live api", "free", "API (Paid Tier)"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Normal || got.Err != nil {
				t.Errorf("sel=%q: got (%s, %v), want (Normal, nil)", sel, got.Status, got.Err)
			}
		}
	})

	t.Run("all tier variants affect both paid and free without single-tier suffix", func(t *testing.T) {
		variants := []struct {
			name string
			inc  []any
		}{
			{"omitted", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}}},
			{"nil", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}, nil}},
			{"empty", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}, []any{}}},
			{"unspecified 0", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}, []any{float64(0)}}},
			{"all 1", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}, []any{float64(1)}}},
			{"both 2 and 3", []any{"i", "Studio issue", float64(1), []any{[]any{float64(1)}}, nil, []any{float64(3)}, []any{float64(2), float64(3)}}},
		}
		for _, v := range variants {
			t.Run(v.name, func(t *testing.T) {
				raw := []any{[]any{[]any{v.inc}}}
				for _, sel := range []string{"Google AI Studio (Paid Tier)", "Google AI Studio (Free Tier)"} {
					got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
					if got.Status != status.Degraded || got.Err != nil {
						t.Errorf("sel=%q: got (%s, %v), want (Degraded, nil)", sel, got.Status, got.Err)
					}
					if strings.Contains(got.Message, "Tier Only]") {
						t.Errorf("sel=%q: unexpected single-tier suffix in %q", sel, got.Message)
					}
				}
			})
		}
	})

	t.Run("update code 5 is active", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"i5", "Ongoing update", float64(1), []any{[]any{float64(1)}, []any{float64(5)}}, nil, []any{float64(1)}},
		}}}
		got := p.parseData(raw, config.MonitorConfig{Components: []string{"api"}}, MonitorResult{})
		if got.Status != status.Degraded || got.Err != nil {
			t.Fatalf("got (%s, %v), want (Degraded, nil)", got.Status, got.Err)
		}
	})

	t.Run("unsupported selectors rejected strictly", func(t *testing.T) {
		raw := []any{[]any{[]any{}}}
		for _, sel := range []string{"gemini-2.5-pro", "paid unknown", "api (enterprise tier)"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Unknown || got.Err == nil {
				t.Errorf("sel=%q: got (%s, %v), want (Unknown, non-nil err)", sel, got.Status, got.Err)
			}
		}
	})
}

func TestGoogleMalformedAndUnknownTiers(t *testing.T) {
	p := &GoogleProvider{}

	t.Run("non-array or non-integer tier is fatal", func(t *testing.T) {
		for _, badTier := range []any{"bad", []any{float64(1.5)}} {
			raw := []any{[]any{[]any{
				[]any{"i", "API issue", float64(2), []any{[]any{float64(1)}}, nil, []any{float64(1)}, badTier},
			}}}
			got := p.parseData(raw, config.MonitorConfig{Components: []string{"api"}}, MonitorResult{})
			if got.Status != status.Unknown || got.Err == nil {
				t.Errorf("badTier=%#v: got (%s, %v), want (Unknown, non-nil err)", badTier, got.Status, got.Err)
			}
		}
	})

	t.Run("active outage with unknown tier 99", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"i99", "Unknown tier outage", float64(2), []any{[]any{float64(1)}}, nil, []any{float64(1)}, []any{float64(99)}},
		}}}
		for _, sel := range []string{"api", "none"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Outage || got.Err == nil {
				t.Errorf("sel=%q: got (%s, %v), want (Outage, non-nil err)", sel, got.Status, got.Err)
			}
		}
		for _, sel := range []string{"API (Paid Tier)", "API (Free Tier)"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Unknown || got.Err == nil {
				t.Errorf("sel=%q: got (%s, %v), want (Unknown, non-nil err)", sel, got.Status, got.Err)
			}
		}
	})

	t.Run("active outage with paid 2 and unknown 99", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"i299", "Paid plus unknown outage", float64(2), []any{[]any{float64(1)}}, nil, []any{float64(1)}, []any{float64(2), float64(99)}},
		}}}
		for _, sel := range []string{"API (Paid Tier)", "api"} {
			got := p.parseData(raw, config.MonitorConfig{Components: []string{sel}}, MonitorResult{})
			if got.Status != status.Outage || got.Err == nil {
				t.Errorf("sel=%q: got (%s, %v), want (Outage, non-nil err)", sel, got.Status, got.Err)
			}
		}
		got := p.parseData(raw, config.MonitorConfig{Components: []string{"API (Free Tier)"}}, MonitorResult{})
		if got.Status != status.Unknown || got.Err == nil {
			t.Errorf("API (Free Tier): got (%s, %v), want (Unknown, non-nil err)", got.Status, got.Err)
		}
	})

	t.Run("resolved incident with unknown tier 99", func(t *testing.T) {
		raw := []any{[]any{[]any{
			[]any{"ir99", "Old unknown tier", float64(2), []any{[]any{float64(4)}}, nil, []any{float64(1)}, []any{float64(99)}},
		}}}
		got := p.parseData(raw, config.MonitorConfig{Components: []string{"api"}}, MonitorResult{})
		if got.Status != status.Unknown || got.Err == nil {
			t.Fatalf("got (%s, %v), want (Unknown, non-nil err)", got.Status, got.Err)
		}
	})
}

func TestGoogleRoundSharesSnapshotAcrossTiers(t *testing.T) {
	var htmlHits, rpcHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			htmlHits.Add(1)
			fmt.Fprint(w, `{"WIu0Nc":"AIzaTestKey123"}`)
		case "/rpc":
			rpcHits.Add(1)
			fmt.Fprint(w, `[[[["inc-free","Free API degraded",1,[[1]],null,[1],[3]]]]]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	oldPage, oldRPC := googleStatusURL, googleHistoryURL
	googleStatusURL = server.URL + "/status"
	googleHistoryURL = server.URL + "/rpc"
	t.Cleanup(func() { googleStatusURL = oldPage; googleHistoryURL = oldRPC })

	monitors := []config.MonitorConfig{
		{Type: "google", Name: "Gemini Paid", Enabled: true, Components: []string{"API (Paid Tier)"}},
		{Type: "google", Name: "Gemini Free", Enabled: true, Components: []string{"API (Free Tier)"}},
	}
	round := NewEngine().NewRound(t.Context(), monitors)
	results := make([]MonitorResult, len(monitors))
	var wg sync.WaitGroup
	for i, m := range monitors {
		wg.Go(func() { results[i] = round.Fetch(t.Context(), m) })
	}
	wg.Wait()

	if htmlHits.Load() != 1 || rpcHits.Load() != 1 {
		t.Fatalf("hits html=%d rpc=%d, want 1/1", htmlHits.Load(), rpcHits.Load())
	}
	if results[0].Status != status.Normal || results[0].Err != nil {
		t.Errorf("Paid: got (%s, %v), want (Normal, nil)", results[0].Status, results[0].Err)
	}
	if results[1].Status != status.Degraded || results[1].Err != nil {
		t.Errorf("Free: got (%s, %v), want (Degraded, nil)", results[1].Status, results[1].Err)
	}
}
