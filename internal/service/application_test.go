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

func TestReviewStateDoesNotBleedBetweenPlans(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	first, err := app.Submit("M81", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Submit("M82", "bea", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = app.Review(first.ID, "lin", "accept", "first"); err != nil {
		t.Fatal(err)
	}
	got, err := app.Review(second.ID, "kai", "reject", "second")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "rejected" || got.Review == nil || got.Review.Reviewer != "kai" {
		t.Fatalf("second review contaminated: %#v status=%s", got.Review, got.Status)
	}
}

func TestReviewEventRetainsPlanIdentity(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M83", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = app.Review(item.ID, "lin", "accept", "one"); err != nil {
		t.Fatal(err)
	}
	got, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range got.Events {
		if e.Kind == "reviewed" && strings.Contains(e.Detail, item.ID) {
			found = true
		}
	}
	if !found {
		t.Fatalf("review events=%#v", got.Events)
	}
}
