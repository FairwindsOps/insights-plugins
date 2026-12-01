package image

import (
	"sort"

	"github.com/fairwindsops/insights-plugins/plugins/trivy/pkg/models"
)

// fallbackCVSSSources follow SeveritySource, in this order, when it has no score.
var fallbackCVSSSources = []string{"nvd", "redhat", "ghsa"}

// pickCVSSScore returns the score of the source Trivy used for the severity (severitySource),
// preferring V4.0, then V3, then V2 within that source.
// When that source has no score, or severitySource is empty, it falls back to nvd, redhat, ghsa,
// then the remaining sources sorted by name, so the result is stable between scans.
// Like Trivy, scores that are not greater than 0 count as missing. It returns nil when no source has a score.
func pickCVSSScore(severitySource string, cvss map[string]models.CVSSEntry) *float64 {
	ordered := append([]string{severitySource}, fallbackCVSSSources...)
	seen := map[string]bool{}
	for _, s := range ordered {
		seen[s] = true
	}
	others := make([]string, 0, len(cvss))
	for s := range cvss {
		if !seen[s] {
			others = append(others, s)
		}
	}
	sort.Strings(others)

	for _, s := range append(ordered, others...) {
		e, ok := cvss[s]
		if !ok {
			continue
		}
		for _, v := range []*float64{e.V40Score, e.V3Score, e.V2Score} {
			if v != nil && *v > 0 {
				return v
			}
		}
	}
	return nil
}
