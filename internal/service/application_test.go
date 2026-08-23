package service_test

import (
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/store"
	"strings"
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

func TestCaptureEventReportsActualProgress(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 2)
	if err != nil {
		t.Fatal(err)
	}
	item, err = app.AddFrame(item.ID, 800, "ha", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	events := item.Events
	if len(events) < 2 || !strings.Contains(events[len(events)-1].Detail, "count=1") {
		t.Fatalf("events=%v", events)
	}
}

func TestEventOrderingMatchesCaptureTimeline(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 2)
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.AddFrame(item.ID, 800, "ha", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	inspected, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if inspected.Events[0].Kind != "created" {
		t.Fatalf("ordered=%v", inspected.Events)
	}
}
