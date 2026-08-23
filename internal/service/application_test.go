package service_test

import (
	"bytes"
	"example.com/skyobservationvault/internal/errorsx"
	"example.com/skyobservationvault/internal/httpapi"
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/store"
	"net/http"
	"net/http/httptest"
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

func TestFullPlanReturnsConflictForExtraFrame(t *testing.T) {
	app := service.NewApplication(store.NewMemoryRepository())
	item, err := app.Submit("M42", "ada", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = app.AddFrame(item.ID, 800, "ha", "abcd"); err != nil {
		t.Fatal(err)
	}
	if _, err = app.AddFrame(item.ID, 800, "ha", "efgh"); !errorsx.IsConflict(err) {
		t.Fatalf("err=%v", err)
	}

	handler := httpapi.NewHandler(app)
	req := httptest.NewRequest(http.MethodPost, "/v1/observations/"+item.ID+"/frames", bytes.NewBufferString(`{"exposure_ms":800,"filter":"ha","checksum":"efgh"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("http status=%d body=%s", rec.Code, rec.Body.String())
	}
}
