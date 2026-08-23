package domain_test

import (
	"example.com/skyobservationvault/internal/domain"
	"testing"
)

func TestObservationProgressAndTransitions(t *testing.T) {
	item := domain.Observation{ID: "obs-000001", Target: "M42", Observer: "ada", RequestedFrames: 1, Status: domain.StatusQueued}
	if item.Progress() != 0 {
		t.Fatal("initial progress")
	}
	frame := domain.Frame{ID: "f1", ExposureMS: 800, Filter: "ha", Checksum: "abcd"}
	if err := item.AddFrame(frame); err != nil {
		t.Fatal(err)
	}
	if item.Status != domain.StatusReady {
		t.Fatal(item.Status)
	}
	if err := item.ApplyReview(domain.Review{Reviewer: "lin", Decision: "accept"}); err != nil {
		t.Fatal(err)
	}
	if item.Status != domain.StatusAccepted {
		t.Fatal(item.Status)
	}
}
func TestValidation(t *testing.T) {
	if domain.ValidateTarget("bad/target") == nil {
		t.Fatal("expected target validation")
	}
	if domain.ValidateFrame(1, "ha", "x") == nil {
		t.Fatal("expected frame validation")
	}
}
