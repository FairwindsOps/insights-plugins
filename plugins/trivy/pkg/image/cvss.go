package image

import (
	"maps"
	"slices"
	"sort"
	"strings"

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

// listCVSSScores returns every score greater than 0, ordered by source name, then V4.0, V3, V2.
func listCVSSScores(cvss map[string]models.CVSSEntry) []models.CVSSScore {
	var scores []models.CVSSScore
	for _, source := range slices.Sorted(maps.Keys(cvss)) {
		e := cvss[source]
		for _, s := range []struct {
			version string
			score   *float64
		}{
			{"4.0", e.V40Score},
			{cvssV3Version(e.V3Vector), e.V3Score},
			{"2.0", e.V2Score},
		} {
			if s.score != nil && *s.score > 0 {
				scores = append(scores, models.CVSSScore{Source: source, Version: s.version, Score: *s.score})
			}
		}
	}
	return scores
}

// cvssV3Version reads the minor version from the vector prefix, because Trivy reports 3.0 and 3.1 in the same field.
// It returns "3" when the vector does not tell.
func cvssV3Version(vector string) string {
	for _, version := range []string{"3.1", "3.0"} {
		if strings.HasPrefix(vector, "CVSS:"+version+"/") {
			return version
		}
	}
	return "3"
}
