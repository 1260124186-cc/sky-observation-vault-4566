package httpapi_test

import (
	"bytes"
	"encoding/json"
	"example.com/skyobservationvault/internal/domain"
	"example.com/skyobservationvault/internal/events"
	"example.com/skyobservationvault/internal/httpapi"
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/store"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func request(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
func TestHTTPObservationWorkflow(t *testing.T) {
	handler := httpapi.NewHandler(service.NewApplication(store.NewMemoryRepository()))
	rec := request(handler, "POST", "/v1/observations", `{"target":"M31","observer":"ada","requested_frames":1}`)
	if rec.Code != 201 {
		t.Fatalf("create=%d", rec.Code)
	}
	rec = request(handler, "POST", "/v1/observations/obs-000001/frames", `{"exposure_ms":800,"filter":"ha","checksum":"abcd"}`)
	if rec.Code != 201 {
		t.Fatalf("frame=%d", rec.Code)
	}
	rec = request(handler, "POST", "/v1/observations/obs-000001/review", `{"reviewer":"lin","decision":"accept","note":"usable"}`)
	if rec.Code != 200 {
		t.Fatalf("review=%d", rec.Code)
	}
	rec = request(handler, "GET", "/v1/observations/obs-000001", "")
	data, _ := io.ReadAll(rec.Body)
	if rec.Code != 200 || !bytes.Contains(data, []byte("M31")) {
		t.Fatalf("inspect=%d %s", rec.Code, data)
	}
}
func TestHTTPHealth(t *testing.T) {
	handler := httpapi.NewHandler(service.NewApplication(store.NewMemoryRepository()))
	rec := request(handler, "GET", "/health", "")
	if rec.Code != 200 {
		t.Fatalf("health=%d", rec.Code)
	}
}

func TestRequestCaptureAfterFramesDoesNotCrash(t *testing.T) {
	h := httpapi.NewHandler(service.NewApplication(store.NewMemoryRepository()))
	rec := request(h, "POST", "/v1/observations", `{"target":"M71","observer":"ada","requested_frames":2}`)
	var made struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	rec = request(h, "POST", "/v1/observations/"+made.ID+"/frames", `{"exposure_ms":800,"filter":"ha","checksum":"abcd"}`)
	if rec.Code != 201 {
		t.Fatalf("frame=%d", rec.Code)
	}
	rec = request(h, "POST", "/v1/observations/"+made.ID+"/review", `{"reviewer":"lin","decision":"request_capture","note":"repeat"}`)
	if rec.Code != 200 {
		t.Fatalf("review=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestResetEventRetainsFrameIdentity(t *testing.T) {
	rec := events.NewRecorder()
	event := rec.Reset(time.Unix(0, 0), domain.ResetReceipt{LastFrameID: "obs-frame-001"})
	if !strings.Contains(event.Detail, "obs-frame-001") {
		t.Fatalf("reset detail=%q", event.Detail)
	}
}
