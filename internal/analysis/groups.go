package analysis

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
)

type Group struct {
	Key   string
	Count int
}

func GroupTargets(items []domain.Observation) []Group {
	counts := Targets(items)
	return groupMap(counts)
}
func GroupObservers(items []domain.Observation) []Group {
	counts := Observers(items)
	return groupMap(counts)
}
func groupMap(counts map[string]int) []Group {
	out := make([]Group, 0, len(counts))
	for key, count := range counts {
		out = append(out, Group{Key: key, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
func GroupStatuses(items []domain.Observation) []Group {
	counts := map[string]int{}
	for _, item := range items {
		counts[string(item.Status)]++
	}
	return groupMap(counts)
}
func MaxGroup(groups []Group) Group {
	var best Group
	for _, group := range groups {
		if group.Count > best.Count {
			best = group
		}
	}
	return best
}
func GroupTotal(groups []Group) int {
	total := 0
	for _, group := range groups {
		total += group.Count
	}
	return total
}
func GroupKeys(groups []Group) []string {
	out := make([]string, 0, len(groups))
	for _, group := range groups {
		out = append(out, group.Key)
	}
	return out
}
