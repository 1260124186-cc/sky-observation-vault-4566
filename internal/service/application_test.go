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

func TestReviewDecisionPersistsAcrossLayers(t *testing.T) {
	base := store.NewMemoryRepository()
	item, err := service.NewApplication(base).Submit("M57", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	repo := &reviewBarrierRepository{Repository: base, arrived: make(chan struct{}, 2), release: make(chan struct{})}
	app := service.NewApplication(repo)
	errs := make(chan error, 2)
	for _, decision := range []string{"accept", "reject"} {
		go func(d string) { _, e := app.Review(item.ID, "lin", d, "clear"); errs <- e }(decision)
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
	reviewed := 0
	for _, event := range got.Events {
		if event.Kind == "reviewed" {
			reviewed++
		}
	}
	if got.Review == nil || reviewed != 2 {
		t.Fatalf("stored review=%#v revision=%d reviewed_events=%d", got.Review, got.ReviewRevision, reviewed)
	}
}

type reviewBarrierRepository struct {
	store.Repository
	arrived chan struct{}
	release chan struct{}
}

func (r *reviewBarrierRepository) Get(id string) (domain.Observation, error) {
	item, err := r.Repository.Get(id)
	r.arrived <- struct{}{}
	<-r.release
	return item, err
}
