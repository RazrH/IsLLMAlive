package app

import (
	"testing"

	"isllmalive/internal/config"
	"isllmalive/internal/providers"
)

func TestStatusPageUsesConfiguredURLWhenPresent(t *testing.T) {
	monitor := config.MonitorConfig{Type: "openai", StatusPage: "https://example.com/status"}

	got := providers.CompleteResult(monitor, "", providers.MonitorResult{StatusPage: "https://provider.example/status"})

	if got.StatusPage != monitor.StatusPage {
		t.Fatalf("StatusPage = %q, want configured URL %q", got.StatusPage, monitor.StatusPage)
	}
}

func TestStatusPageKeepsProviderDefaultWhenConfigIsEmpty(t *testing.T) {
	providerURL := "https://provider.example/status"

	got := providers.CompleteResult(config.MonitorConfig{Type: "openai"}, "", providers.MonitorResult{StatusPage: providerURL})

	if got.StatusPage != providerURL {
		t.Fatalf("StatusPage = %q, want provider URL %q", got.StatusPage, providerURL)
	}
}
