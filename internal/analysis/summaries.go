package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"fmt"
)

func SummaryLine(item domain.Observation) string {
	return fmt.Sprintf("%s %s %d/%d", item.ID, item.Status, len(item.Frames), item.RequestedFrames)
}
func SummaryLines(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, SummaryLine(item))
	}
	return out
}
func TargetNames(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Target)
	}
	return out
}
func ObserverNames(items []domain.Observation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Observer)
	}
	return out
}
func HasTarget(items []domain.Observation, target string) bool {
	for _, item := range items {
		if item.Target == target {
			return true
		}
	}
	return false
}
func HasObserver(items []domain.Observation, observer string) bool {
	for _, item := range items {
		if item.Observer == observer {
			return true
		}
	}
	return false
}
func FindByID(items []domain.Observation, id string) (domain.Observation, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return domain.Observation{}, false
}
