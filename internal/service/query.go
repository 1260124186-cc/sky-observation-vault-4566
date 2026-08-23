package service

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
)

func SortObservations(items []domain.Observation) []domain.Observation {
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items
}
func Summaries(items []domain.Observation) []domain.Summary {
	out := make([]domain.Summary, 0, len(items))
	for _, item := range items {
		out = append(out, item.Summary())
	}
	return out
}
func CountReady(items []domain.Observation) int {
	n := 0
	for _, item := range items {
		if item.Status == domain.StatusReady {
			n++
		}
	}
	return n
}
