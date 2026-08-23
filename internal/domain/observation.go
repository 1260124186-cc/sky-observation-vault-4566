package domain

import (
	"example.com/skyobservationvault/internal/errorsx"
	"strings"
	"time"
)

type Status string

const (
	StatusQueued       Status = "queued"
	StatusCapturing    Status = "capturing"
	StatusReady        Status = "ready_for_review"
	StatusAccepted     Status = "accepted"
	StatusRejected     Status = "rejected"
	StatusNeedsCapture Status = "needs_capture"
)

type Observation struct {
	// ReviewRevision coordinates the review state passed through persistence.
	ReviewRevision  uint64    `json:"review_revision"`
	ID              string    `json:"id"`
	Target          string    `json:"target"`
	Observer        string    `json:"observer"`
	RequestedFrames int       `json:"requested_frames"`
	Status          Status    `json:"status"`
	Frames          []Frame   `json:"frames"`
	Review          *Review   `json:"review,omitempty"`
	Reviews         []Review  `json:"reviews,omitempty"`
	Events          []Event   `json:"events"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
type Frame struct {
	ID         string    `json:"id"`
	ExposureMS int       `json:"exposure_ms"`
	Filter     string    `json:"filter"`
	Checksum   string    `json:"checksum"`
	CapturedAt time.Time `json:"captured_at"`
}
type Review struct {
	Reviewer   string    `json:"reviewer"`
	Decision   string    `json:"decision"`
	Note       string    `json:"note"`
	ReviewedAt time.Time `json:"reviewed_at"`
}
type Event struct {
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
	At     time.Time `json:"at"`
}

func (o Observation) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Target) == "" || strings.TrimSpace(o.Observer) == "" || o.RequestedFrames < 1 || o.RequestedFrames > 12 {
		return errorsx.ErrInvalid
	}
	return nil
}
func (o Observation) FrameCount() int { return len(o.Frames) }
func (o Observation) Progress() float64 {
	if o.RequestedFrames == 0 {
		return 0
	}
	return float64(len(o.Frames)) / float64(o.RequestedFrames)
}
func (o *Observation) AddFrame(frame Frame) error {
	if o.Status == StatusAccepted || o.Status == StatusRejected {
		return errorsx.ErrConflict
	}
	if len(o.Frames) >= o.RequestedFrames {
		return errorsx.ErrConflict
	}
	o.Frames = append(o.Frames, frame)
	if len(o.Frames) == o.RequestedFrames {
		o.Status = StatusReady
	} else {
		o.Status = StatusCapturing
	}
	return nil
}
func (o *Observation) ApplyReview(review Review) error {
	switch review.Decision {
	case "accept":
		o.Status = StatusAccepted
	case "reject":
		o.Status = StatusRejected
	case "request_capture":
		o.Status = StatusNeedsCapture
	default:
		return errorsx.ErrInvalid
	}
	o.Review = &review
	o.Reviews = append(o.Reviews, review)
	return nil
}
func (o Observation) Clone() Observation {
	copy := o
	copy.Frames = append([]Frame(nil), o.Frames...)
	copy.Reviews = append([]Review(nil), o.Reviews...)
	copy.Events = append([]Event(nil), o.Events...)
	if o.Review != nil {
		r := *o.Review
		copy.Review = &r
	}
	return copy
}
