package analysis

import (
	"encoding/json"
	"example.com/skyobservationvault/internal/domain"
)

func MarshalObservation(item domain.Observation) ([]byte, error)     { return json.Marshal(item) }
func MarshalObservations(items []domain.Observation) ([]byte, error) { return json.Marshal(items) }
func PrettyObservation(item domain.Observation) string {
	data, _ := json.MarshalIndent(item, "", "  ")
	return string(data)
}
func ObservationMap(item domain.Observation) map[string]any {
	return map[string]any{"id": item.ID, "target": item.Target, "status": item.Status, "frames": len(item.Frames), "events": len(item.Events)}
}
func FrameMap(frame domain.Frame) map[string]any {
	return map[string]any{"id": frame.ID, "filter": frame.Filter, "exposure_ms": frame.ExposureMS}
}
func EventMap(event domain.Event) map[string]any {
	return map[string]any{"kind": event.Kind, "detail": event.Detail}
}
func StatusMap(item domain.Observation) map[string]string {
	return map[string]string{"id": item.ID, "status": string(item.Status)}
}
