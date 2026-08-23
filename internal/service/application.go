package service

import (
	"example.com/skyobservationvault/internal/clock"
	"example.com/skyobservationvault/internal/domain"
	"example.com/skyobservationvault/internal/errorsx"
	"example.com/skyobservationvault/internal/events"
	"example.com/skyobservationvault/internal/ids"
	"example.com/skyobservationvault/internal/ingest"
	"example.com/skyobservationvault/internal/metrics"
	"example.com/skyobservationvault/internal/review"
	"example.com/skyobservationvault/internal/store"
	"strings"
)

type Application struct {
	repo    store.Repository
	clock   clock.Clock
	events  events.Recorder
	ingest  ingest.Service
	review  review.Service
	metrics *metrics.Counters
}

func NewApplication(repo store.Repository) *Application {
	c := clock.RealClock{}
	return &Application{repo: repo, clock: c, events: events.NewRecorder(), ingest: ingest.NewService(c), review: review.NewService(c), metrics: metrics.NewCounters()}
}
func (a *Application) Submit(target, observer string, requested int) (domain.Observation, error) {
	if err := domain.ValidateTarget(target); err != nil {
		return domain.Observation{}, err
	}
	if err := domain.ValidateObserver(observer); err != nil {
		return domain.Observation{}, err
	}
	now := a.clock.Now()
	item := domain.Observation{ID: ids.NextObservationID(), Target: strings.TrimSpace(target), Observer: strings.TrimSpace(observer), RequestedFrames: requested, Status: domain.StatusQueued, CreatedAt: now, UpdatedAt: now}
	if err := item.Validate(); err != nil {
		return item, err
	}
	item.Events = append(item.Events, a.events.Created(now, item.Target))
	if err := a.repo.Create(item); err != nil {
		return item, err
	}
	a.metrics.Created.Add(1)
	return item, nil
}
func (a *Application) Inspect(id string) (domain.Observation, error) { return a.repo.Get(id) }

type CaptureFault struct{ failure *domain.FrameFailure }

func (f *CaptureFault) Error() string { return f.failure.Error() }
func (f *CaptureFault) Unwrap() error { return f.failure }

func (a *Application) AddFrame(id string, exposure int, filter, checksum string) (domain.Observation, error) {
	item, err := a.repo.Get(id)
	if err != nil {
		return item, &CaptureFault{failure: domain.NewFrameFailure(err)}
	}
	updated, frame, failure := a.ingest.AcceptFrame(item, exposure, filter, checksum)
	if failure != nil {
		return item, &CaptureFault{failure: failure}
	}
	updated.UpdatedAt = a.clock.Now()
	updated.Events = append(updated.Events, a.events.FrameAdded(updated.UpdatedAt, frame.ID, updated.FrameCount()))
	if err := a.repo.Update(updated); err != nil {
		return item, &CaptureFault{failure: domain.NewFrameFailure(err)}
	}
	a.metrics.Frames.Add(1)
	return updated, nil
}
func (a *Application) Review(id, reviewer, decision, note string) (domain.Observation, error) {
	item, err := a.repo.Get(id)
	if err != nil {
		return item, err
	}
	updated, err := a.review.Decide(item, reviewer, decision, note)
	if err != nil {
		return item, err
	}
	updated.UpdatedAt = a.clock.Now()
	updated.Events = append(updated.Events, a.events.Reviewed(updated.UpdatedAt, decision))
	if decision == "request_capture" {
		updated.Events = append(updated.Events, a.events.Reset(updated.UpdatedAt))
	}
	if err := a.repo.Update(updated); err != nil {
		return item, &CaptureFault{failure: domain.NewFrameFailure(err)}
	}
	a.metrics.Reviews.Add(1)
	return updated, nil
}
func (a *Application) List() []domain.Observation  { return a.repo.List() }
func (a *Application) Counters() map[string]uint64 { return a.metrics.Snapshot() }
func PublicStatus(item domain.Observation) string  { return string(item.Status) }
func IsMissing(err error) bool                     { return errorsx.IsNotFound(err) }
