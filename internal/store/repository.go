package store

import (
	"example.com/skyobservationvault/internal/domain"
	"example.com/skyobservationvault/internal/errorsx"
	"sync"
)

type Repository interface {
	Create(domain.Observation) error
	Get(string) (domain.Observation, error)
	PersistReview(domain.Observation, uint64) error
	Update(domain.Observation) error
	List() []domain.Observation
}
type MemoryRepository struct {
	mu    sync.RWMutex
	items map[string]domain.Observation
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{items: make(map[string]domain.Observation)}
}
func (r *MemoryRepository) Create(item domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[item.ID]; ok {
		return errorsx.ErrConflict
	}
	r.items[item.ID] = item.Clone()
	return nil
}
func (r *MemoryRepository) Get(id string) (domain.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[id]
	if !ok {
		return domain.Observation{}, errorsx.ErrNotFound
	}
	return item.Clone(), nil
}
func (r *MemoryRepository) PersistReview(item domain.Observation, observedRevision uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[item.ID]
	if !ok {
		return errorsx.ErrNotFound
	}
	// Concurrent review path: when another review already advanced the revision
	// since this caller observed the observation, both review records and events
	// must be retained. Merge this item onto the current persisted state so the
	// later decision becomes the final observation state while both review
	// records and their events remain in history.
	if current.ReviewRevision >= item.ReviewRevision {
		merged := current.Clone()
		// Append any reviews from this attempt that are not already persisted.
		for _, rv := range item.Reviews {
			seen := false
			for _, cr := range merged.Reviews {
				if cr.Reviewer == rv.Reviewer && cr.ReviewedAt.Equal(rv.ReviewedAt) {
					seen = true
					break
				}
			}
			if !seen {
				merged.Reviews = append(merged.Reviews, rv)
			}
		}
		// Append this attempt's events that are not already persisted.
		for _, e := range item.Events {
			seen := false
			for _, ce := range merged.Events {
				if ce.Kind == e.Kind && ce.Detail == e.Detail && ce.At.Equal(e.At) {
					seen = true
					break
				}
			}
			if !seen {
				merged.Events = append(merged.Events, e)
			}
		}
		// The later decision wins for the final observation state.
		merged.Status = item.Status
		merged.Review = item.Review
		merged.UpdatedAt = item.UpdatedAt
		merged.ReviewRevision = item.ReviewRevision + 1
		r.items[item.ID] = merged.Clone()
		return nil
	}
	r.items[item.ID] = item.Clone()
	return nil
}
func (r *MemoryRepository) Update(item domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[item.ID]; !ok {
		return errorsx.ErrNotFound
	}
	r.items[item.ID] = item.Clone()
	return nil
}
func (r *MemoryRepository) List() []domain.Observation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Observation, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item.Clone())
	}
	return out
}
