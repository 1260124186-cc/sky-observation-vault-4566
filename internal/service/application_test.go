package service_test

import (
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

func TestInspectionSnapshotDoesNotAliasFrames(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	item, err = app.AddFrame(item.ID, 800, "ha", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.Frames[0].Filter = "tampered"
	again, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Frames[0].Filter != "ha" {
		t.Fatalf("stored frame mutated: %#v", again.Frames[0])
	}
}

func TestListSnapshotDoesNotAliasEvents(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	list := app.List()
	list[0].Events[0].Detail = "tampered"
	again, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Events[0].Detail == "tampered" {
		t.Fatal("stored event mutated through list snapshot")
	}
}
