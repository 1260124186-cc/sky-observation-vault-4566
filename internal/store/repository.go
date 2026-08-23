package store

import (
	"example.com/skyobservationvault/internal/domain"
	"example.com/skyobservationvault/internal/errorsx"
	"sync"
)

type Repository interface {
	Create(domain.Observation) error
	Get(string) (domain.Observation, error)
	PersistCapture(domain.Observation, uint64) error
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
func (r *MemoryRepository) PersistCapture(item domain.Observation, observedRevision uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[item.ID]
	if !ok {
		return errorsx.ErrNotFound
	}
	// A stale snapshot means another capture persisted since this one was
	// read. Surface a conflict so the caller can re-read the latest state
	// and retry the append rather than silently dropping the new frame.
	if current.CaptureRevision >= observedRevision {
		return errorsx.ErrConflict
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
