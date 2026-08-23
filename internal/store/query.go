package store

import (
	"example.com/skyobservationvault/internal/domain"
	"sort"
)

func SortByCreated(items []domain.Observation) []domain.Observation {
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items
}
func FilterStatus(items []domain.Observation, status domain.Status) []domain.Observation {
	out := make([]domain.Observation, 0)
	for _, item := range items {
		if item.Status == status {
			out = append(out, item)
		}
	}
	return out
}
