package analysis

import (
	"fmt"
	"strings"

	"example.com/skyobservationvault/internal/domain"
)

type Report struct {
	ID       string
	Headline string
	Status   string
	Progress int
	Healthy  bool
}

func BuildReport(item domain.Observation) Report {
	return Report{ID: item.ID, Headline: fmt.Sprintf("%s on %s", item.Observer, item.Target), Status: string(item.Status), Progress: Percent(item), Healthy: ObservationChecks(item)}
}
func (r Report) Valid() bool                        { return r.ID != "" && r.Headline != "" && r.Status != "" }
func (r Report) String() string                     { return fmt.Sprintf("%s [%s] %d%%", r.Headline, r.Status, r.Progress) }
func (r Report) Tokens() []string                   { return strings.Fields(r.String()) }
func (r Report) Complete() bool                     { return r.Progress >= 100 }
func (r Report) NeedsReview() bool                  { return r.Status == string(domain.StatusReady) }
func (r Report) NeedsCapture() bool                 { return r.Status == string(domain.StatusNeedsCapture) }
func ReportHeadline(item domain.Observation) string { return BuildReport(item).Headline }
