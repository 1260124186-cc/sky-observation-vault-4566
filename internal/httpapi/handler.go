package httpapi

import (
	"example.com/skyobservationvault/internal/errorsx"
	"example.com/skyobservationvault/internal/middleware"
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/transport"
	"fmt"
	"net/http"
	"strings"
)

type Handler struct{ app *service.Application }

func NewHandler(app *service.Application) http.Handler {
	h := &Handler{app: app}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/v1/observations", h.observations)
	mux.HandleFunc("/v1/observations/", h.observation)
	return middleware.Access(middleware.JSON(mux))
}
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if !transport.Method(r, "GET") {
		transport.Error(w, 405, "method not allowed")
		return
	}
	transport.Write(w, 200, map[string]any{"status": "ok", "service": "sky-observation-vault", "metrics": h.app.Counters()})
}
func (h *Handler) observations(w http.ResponseWriter, r *http.Request) {
	if transport.Method(r, "GET") {
		transport.Write(w, 200, map[string]any{"observations": h.app.List()})
		return
	}
	if !transport.Method(r, "POST") {
		transport.Error(w, 405, "method not allowed")
		return
	}
	var req struct {
		Target          string `json:"target"`
		Observer        string `json:"observer"`
		RequestedFrames int    `json:"requested_frames"`
	}
	if err := transport.Decode(r, &req); err != nil {
		transport.Error(w, 400, "invalid json")
		return
	}
	item, err := h.app.Submit(req.Target, req.Observer, req.RequestedFrames)
	if err != nil {
		transport.Error(w, 400, err.Error())
		return
	}
	transport.Write(w, 201, item)
}
func (h *Handler) observation(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "v1" || parts[1] != "observations" {
		transport.Error(w, 404, "not found")
		return
	}
	id := parts[2]
	if len(parts) == 3 {
		h.inspect(w, r, id)
		return
	}
	switch parts[3] {
	case "frames":
		h.frame(w, r, id)
	case "review":
		h.review(w, r, id)
	default:
		transport.Error(w, 404, "not found")
	}
}
func (h *Handler) inspect(w http.ResponseWriter, r *http.Request, id string) {
	if !transport.Method(r, "GET") {
		transport.Error(w, 405, "method not allowed")
		return
	}
	item, err := h.app.Inspect(id)
	if errorsx.IsNotFound(err) {
		transport.Error(w, 404, err.Error())
		return
	}
	if err != nil {
		transport.Error(w, 500, err.Error())
		return
	}
	transport.Write(w, 200, item)
}
func (h *Handler) frame(w http.ResponseWriter, r *http.Request, id string) {
	if !transport.Method(r, "POST") {
		transport.Error(w, 405, "method not allowed")
		return
	}
	var req struct {
		ExposureMS int    `json:"exposure_ms"`
		Filter     string `json:"filter"`
		Checksum   string `json:"checksum"`
	}
	if err := transport.Decode(r, &req); err != nil {
		transport.Error(w, 400, "invalid json")
		return
	}
	item, fault := h.app.AddFrame(id, req.ExposureMS, req.Filter, req.Checksum)
	if fault != nil {
		h.writeCaptureError(w, fault)
		return
	}
	transport.Write(w, 201, map[string]any{"observation": item, "frame_count": item.FrameCount(), "progress": item.Progress()})
}
func (h *Handler) review(w http.ResponseWriter, r *http.Request, id string) {
	if !transport.Method(r, "POST") {
		transport.Error(w, 405, "method not allowed")
		return
	}
	var req struct {
		Reviewer string `json:"reviewer"`
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	if err := transport.Decode(r, &req); err != nil {
		transport.Error(w, 400, "invalid json")
		return
	}
	item, err := h.app.Review(id, req.Reviewer, req.Decision, req.Note)
	if err != nil {
		h.writeAppError(w, err)
		return
	}
	transport.Write(w, 200, map[string]any{"observation": item, "decision": req.Decision, "status": service.PublicStatus(item)})
}
func (h *Handler) writeCaptureError(w http.ResponseWriter, fault error) {
	h.writeAppError(w, fault)
}
func (h *Handler) writeAppError(w http.ResponseWriter, err error) {
	status := 400
	if errorsx.IsNotFound(err) {
		status = 404
	}
	if errorsx.IsConflict(err) {
		status = 409
	}
	transport.Error(w, status, fmt.Sprint(err))
}
