package analysis

import "example.com/skyobservationvault/internal/domain"

type Health struct {
	Valid    bool
	Active   int
	Closed   int
	Captured int
}

func Assess(items []domain.Observation) Health {
	h := Health{Valid: true}
	for _, item := range items {
		if !ValidObservation(item) {
			h.Valid = false
		}
		if IsClosed(item) {
			h.Closed++
		} else {
			h.Active++
		}
		h.Captured += len(item.Frames)
	}
	return h
}
func (h Health) Ready() bool { return h.Valid && h.Active >= 0 }
func (h Health) Label() string {
	if !h.Valid {
		return "invalid"
	}
	if h.Closed > 0 {
		return "reviewed"
	}
	return "collecting"
}
func (h Health) Merge(other Health) Health {
	return Health{Valid: h.Valid && other.Valid, Active: h.Active + other.Active, Closed: h.Closed + other.Closed, Captured: h.Captured + other.Captured}
}
func (h Health) Score() int {
	score := 0
	if h.Valid {
		score += 50
	}
	score += h.Captured * 5
	if h.Closed > 0 {
		score += 25
	}
	return score
}
func HealthFor(item domain.Observation) Health   { return Assess([]domain.Observation{item}) }
func HealthLabel(item domain.Observation) string { return HealthFor(item).Label() }
