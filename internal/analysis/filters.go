package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"strings"
)

func NormalizeLabels(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(strings.ToLower(v))
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
func UniqueLabels(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range NormalizeLabels(values) {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
func ContainsLabel(values []string, target string) bool {
	target = strings.ToLower(strings.TrimSpace(target))
	for _, v := range values {
		if strings.ToLower(strings.TrimSpace(v)) == target {
			return true
		}
	}
	return false
}
func ObservationFilters(item domain.Observation) []string {
	out := make([]string, 0, len(item.Frames))
	for _, frame := range item.Frames {
		out = append(out, frame.Filter)
	}
	return UniqueLabels(out)
}
func HasFilter(item domain.Observation, filter string) bool {
	return ContainsLabel(ObservationFilters(item), filter)
}
func FilterCount(item domain.Observation, filter string) int {
	n := 0
	for _, frame := range item.Frames {
		if strings.EqualFold(frame.Filter, filter) {
			n++
		}
	}
	return n
}
func JoinLabels(values []string) string { return strings.Join(UniqueLabels(values), ",") }
