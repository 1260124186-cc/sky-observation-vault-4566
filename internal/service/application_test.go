package service_test

import (
	"example.com/skyobservationvault/internal/metrics"
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/store"
	"testing"
)

func TestApplicationLifecycle(t *testing.T) {
	repo := store.NewMemoryRepository()
	app := service.NewApplication(repo)
	item, err := app.Submit("M42", "ada", 2)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != "queued" {
		t.Fatalf("status=%s", item.Status)
	}
	item, err = app.AddFrame(item.ID, 800, "ha", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != "capturing" || item.FrameCount() != 1 {
		t.Fatalf("unexpected capture %#v", item)
	}
	item, err = app.AddFrame(item.ID, 800, "ha", "efgh")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != "ready_for_review" {
		t.Fatalf("status=%s", item.Status)
	}
	item, err = app.Review(item.ID, "lin", "accept", "usable")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != "accepted" {
		t.Fatalf("status=%s", item.Status)
	}
}
func TestApplicationRejectsInvalidInputs(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	if _, err := app.Submit("", "a", 1); err == nil {
		t.Fatal("expected invalid target")
	}
}

func TestMetricsStayAlignedAfterWorkflow(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	item, err = app.AddFrame(item.ID, 800, "ha", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = app.Review(item.ID, "lin", "accept", "usable"); err != nil {
		t.Fatal(err)
	}
	c := app.Counters()
	if c["created"] != 1 || c["frames"] != 1 || c["reviews"] != 1 {
		t.Fatalf("counters=%v", c)
	}
}

func TestMetricExportsKeepCounterNames(t *testing.T) {
	counters := map[string]uint64{"created": 1, "frames": 2, "reviews": 3}
	if got := metrics.Line(counters, "frames"); got != "frames 2" {
		t.Fatalf("line=%q", got)
	}
	labels := metrics.LabelSet(counters)
	if labels[1] != "frames=2" || labels[2] != "reviews=3" {
		t.Fatalf("labels=%v", labels)
	}
	if metrics.Total(counters) != 6 {
		t.Fatalf("total=%d", metrics.Total(counters))
	}
}
