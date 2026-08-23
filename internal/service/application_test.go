package service_test

import (
	"example.com/skyobservationvault/internal/domain"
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

type barrierRepository struct {
	store.Repository
	arrived chan struct{}
	release chan struct{}
}

func (r *barrierRepository) Get(id string) (domain.Observation, error) {
	item, err := r.Repository.Get(id)
	r.arrived <- struct{}{}
	<-r.release
	return item, err
}
func TestConcurrentCaptureDoesNotLoseFrames(t *testing.T) {
	base := store.NewMemoryRepository()
	repo := &barrierRepository{Repository: base, arrived: make(chan struct{}, 2), release: make(chan struct{})}
	app := service.NewApplication(repo)
	item, err := app.Submit("M51", "ada", 2)
	if err != nil {
		t.Fatal(err)
	}
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func(i int) { _, e := app.AddFrame(item.ID, 800, "ha", string(rune('a'+i))+"bcd"); errs <- e }(i)
	}
	<-repo.arrived
	<-repo.arrived
	close(repo.release)
	if e := <-errs; e != nil {
		t.Fatal(e)
	}
	if e := <-errs; e != nil {
		t.Fatal(e)
	}
	got, err := app.Inspect(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.FrameCount() != 2 || got.Status != "ready_for_review" {
		t.Fatalf("captured=%d status=%s", got.FrameCount(), got.Status)
	}
}
