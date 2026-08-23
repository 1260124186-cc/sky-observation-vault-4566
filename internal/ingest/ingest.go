package ingest

import (
	"example.com/skyobservationvault/internal/clock"
	"example.com/skyobservationvault/internal/domain"
	"example.com/skyobservationvault/internal/errorsx"
	"example.com/skyobservationvault/internal/ids"
)

type Service struct{ clock clock.Clock }

func NewService(c clock.Clock) Service { return Service{clock: c} }
func (s Service) AcceptFrame(observation domain.Observation, exposure int, filter, checksum string) (domain.Observation, domain.Frame, error) {
	if err := domain.ValidateFrame(exposure, filter, checksum); err != nil {
		return observation, domain.Frame{}, err
	}
	frame := domain.Frame{ID: ids.NextFrameID(observation.ID, len(observation.Frames)+1), ExposureMS: exposure, Filter: filter, Checksum: checksum, CapturedAt: s.clock.Now()}
	if err := observation.AddFrame(frame); err != nil {
		return observation, domain.Frame{}, errorsx.ErrConflict
	}
	// The revision belongs to the snapshot read by the application and is
	// later used by the repository to reject stale capture writes.
	observation.CaptureRevision++
	return observation, frame, nil
}
func (s Service) CanCapture(observation domain.Observation) bool {
	return observation.Status != domain.StatusAccepted && observation.Status != domain.StatusRejected && len(observation.Frames) < observation.RequestedFrames
}
func (s Service) Remaining(observation domain.Observation) int {
	n := observation.RequestedFrames - len(observation.Frames)
	if n < 0 {
		return 0
	}
	return n
}
