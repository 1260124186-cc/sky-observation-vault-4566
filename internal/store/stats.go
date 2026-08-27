package store

import "example.com/skyobservationvault/internal/domain"

type Statistics struct {
	Total        int
	Queued       int
	Capturing    int
	Ready        int
	Accepted     int
	Rejected     int
	NeedsCapture int
}

func ComputeStatistics(items []domain.Observation) Statistics {
	var s Statistics
	s.Total = len(items)
	for _, item := range items {
		switch item.Status {
		case domain.StatusQueued:
			s.Queued++
		case domain.StatusCapturing:
			s.Capturing++
		case domain.StatusReady:
			s.Ready++
		case domain.StatusAccepted:
			s.Accepted++
		case domain.StatusRejected:
			s.Rejected++
		case domain.StatusNeedsCapture:
			s.NeedsCapture++
		}
	}
	return s
}
func (s Statistics) Active() int { return s.Queued + s.Capturing + s.Ready + s.NeedsCapture }
func (s Statistics) Closed() int { return s.Accepted + s.Rejected }
func (s Statistics) Empty() bool { return s.Total == 0 }
