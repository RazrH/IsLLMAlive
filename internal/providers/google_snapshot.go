package providers

import (
	"errors"
	"fmt"
	"isllmalive/internal/config"
	"isllmalive/internal/status"
	"slices"
	"strings"
)

type googleIncident struct {
	severity   status.Status
	title      string
	components []float64
	resolved   bool
	allTiers   bool
	paidTier   bool
	freeTier   bool
}

func (inc googleIncident) matchesTier(t googleTier) bool {
	if t == googleTierAll || inc.allTiers {
		return true
	}
	switch t {
	case googleTierPaid:
		return inc.paidTier
	case googleTierFree:
		return inc.freeTier
	default:
		return false
	}
}

func (inc googleIncident) displayTitle() string {
	if !inc.allTiers && inc.freeTier && !inc.paidTier {
		return inc.title + " [Free Tier Only]"
	}
	if !inc.allTiers && inc.paidTier && !inc.freeTier {
		return inc.title + " [Paid Tier Only]"
	}
	return inc.title
}

type googleSnapshot struct {
	incidents []googleIncident
	invalid   error
}

func decodeGoogleSnapshot(raw []any) (snapshot, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("Google root missing")
	}
	first, ok := raw[0].([]any)
	if !ok || len(first) == 0 {
		return nil, fmt.Errorf("Google level 1 missing")
	}
	records, ok := first[0].([]any)
	if !ok {
		return nil, fmt.Errorf("Google incidents array missing")
	}
	s := googleSnapshot{incidents: make([]googleIncident, 0, len(records))}
	var issues problems
	for i, raw := range records {
		inc, warnErr, fatalErr := parseGoogleIncident(raw)
		if fatalErr != nil {
			issues.add(fmt.Errorf("incident %d: %w", i, fatalErr))
			continue
		}
		if warnErr != nil {
			issues.add(fmt.Errorf("incident %d: %w", i, warnErr))
		}
		s.incidents = append(s.incidents, inc)
	}
	s.invalid = issues.err()
	return s, nil
}
func (s googleSnapshot) evaluate(m config.MonitorConfig, b MonitorResult) MonitorResult {
	if names := m.ComponentNames(); len(names) > 0 {
		components := make([]ComponentStatus, 0, len(names))
		for _, name := range names {
			target, ok := parseGoogleSelector(name)
			r := MonitorResult{Status: status.Unknown}
			if !ok {
				r.Err = fmt.Errorf("unsupported Google component %q", name)
				r.Message = r.Err.Error()
			} else {
				r = s.forTarget(target)
			}
			b.Err = errors.Join(b.Err, r.Err)
			components = append(components, ComponentStatus{Name: name, Status: r.Status, Message: r.Message})
		}
		return aggregateComponentStatuses(b, components)
	}
	result := s.forTarget(googleTarget{componentID: -1, tier: googleTierAll})
	b.Status = result.Status
	b.Message = result.Message
	b.Err = result.Err
	return b
}
func (s googleSnapshot) forTarget(target googleTarget) MonitorResult {
	r := MonitorResult{Status: status.Normal, Message: "operational"}
	var issues problems
	issues.add(s.invalid)
	var titles []string
	for _, inc := range s.incidents {
		if inc.resolved {
			continue
		}
		if target.componentID != -1 {
			if inc.components == nil {
				issues.add(fmt.Errorf("incident components missing"))
				continue
			}
			if !slices.Contains(inc.components, target.componentID) {
				continue
			}
		}
		if !inc.matchesTier(target.tier) {
			continue
		}
		if inc.severity > r.Status {
			r.Status = inc.severity
		}
		titles = append(titles, inc.displayTitle())
	}
	if len(titles) > 0 {
		r.Message = strings.Join(titles, ", ")
	}
	return incomplete(r, issues.err())
}
