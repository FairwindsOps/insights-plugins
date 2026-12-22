package image

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/fairwindsops/insights-plugins/plugins/trivy/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func f(v float64) *float64 { return &v }

func TestPickCVSSScore(t *testing.T) {
	tests := []struct {
		name           string
		severitySource string
		in             map[string]models.CVSSEntry
		want           *float64
	}{
		{"nil map", "", nil, nil},
		{"no scores", "nvd", map[string]models.CVSSEntry{"nvd": {}}, nil},
		{"severity source wins over nvd", "redhat", map[string]models.CVSSEntry{"redhat": {V3Score: f(5.5)}, "nvd": {V40Score: f(9.8)}}, f(5.5)},
		{"v4 over v3 over v2 in source", "nvd", map[string]models.CVSSEntry{"nvd": {V2Score: f(2), V3Score: f(3), V40Score: f(4)}}, f(4)},
		{"v3 over v2 in source", "nvd", map[string]models.CVSSEntry{"nvd": {V2Score: f(2), V3Score: f(3)}}, f(3)},
		{"v2 only", "nvd", map[string]models.CVSSEntry{"nvd": {V2Score: f(6.5)}}, f(6.5)},
		{"source version beats other source's newer version", "redhat", map[string]models.CVSSEntry{"redhat": {V2Score: f(5)}, "nvd": {V40Score: f(9)}}, f(5)},
		{"severity source without score falls back", "redhat", map[string]models.CVSSEntry{"redhat": {}, "nvd": {V3Score: f(7)}}, f(7)},
		{"severity source missing from map falls back", "debian", map[string]models.CVSSEntry{"nvd": {V3Score: f(7)}}, f(7)},
		{"no severity source: nvd over redhat", "", map[string]models.CVSSEntry{"redhat": {V3Score: f(5)}, "nvd": {V3Score: f(7)}}, f(7)},
		{"no severity source: redhat over ghsa over other", "", map[string]models.CVSSEntry{"zzz": {V3Score: f(1)}, "ghsa": {V3Score: f(2)}, "redhat": {V3Score: f(3)}}, f(3)},
		{"no severity source: other sources sorted", "", map[string]models.CVSSEntry{"julia": {V3Score: f(2)}, "bitnami": {V3Score: f(1)}, "alpha": {V3Score: f(3)}}, f(3)},
		{"zero counts as missing", "nvd", map[string]models.CVSSEntry{"nvd": {V40Score: f(0), V3Score: f(6)}}, f(6)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// repeat so random map iteration would show up as flakiness
			for range 50 {
				assert.Equal(t, tt.want, pickCVSSScore(tt.severitySource, tt.in))
			}
		})
	}
}

func TestListCVSSScores(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]models.CVSSEntry
		want []models.CVSSScore
	}{
		{"nil map", nil, nil},
		{"no scores", map[string]models.CVSSEntry{"nvd": {}}, nil},
		{"zero score is skipped", map[string]models.CVSSEntry{"nvd": {V40Score: f(0), V2Score: f(5)}}, []models.CVSSScore{{Source: "nvd", Version: "2.0", Score: 5}}},
		{"several sources, 3.0 and 3.1", map[string]models.CVSSEntry{
			"redhat": {V3Score: f(5.9), V3Vector: "CVSS:3.0/AV:N"},
			"nvd":    {V3Score: f(7.5), V3Vector: "CVSS:3.1/AV:N"},
			"ghsa":   {V40Score: f(8.7)},
		}, []models.CVSSScore{
			{Source: "ghsa", Version: "4.0", Score: 8.7},
			{Source: "nvd", Version: "3.1", Score: 7.5},
			{Source: "redhat", Version: "3.0", Score: 5.9},
		}},
		{"several versions in one source", map[string]models.CVSSEntry{
			"nvd": {V2Score: f(5), V3Score: f(7.5), V3Vector: "CVSS:3.1/AV:N", V40Score: f(8.7)},
		}, []models.CVSSScore{
			{Source: "nvd", Version: "4.0", Score: 8.7},
			{Source: "nvd", Version: "3.1", Score: 7.5},
			{Source: "nvd", Version: "2.0", Score: 5},
		}},
		{"v3 without vector", map[string]models.CVSSEntry{"nvd": {V3Score: f(7.5)}}, []models.CVSSScore{{Source: "nvd", Version: "3", Score: 7.5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// repeat so random map iteration would show up as flakiness
			for range 50 {
				assert.Equal(t, tt.want, listCVSSScores(tt.in))
			}
		})
	}
}

func TestMinimizeCVSSFromTrivyFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/trivy/schema_v2_example.json")
	require.NoError(t, err)
	var results models.TrivyResults
	require.NoError(t, json.Unmarshal(data, &results))

	report := Minimize([]models.ImageReport{{ID: "img@sha256:a", Name: "alpine:latest", Reports: results.Results}},
		models.MinimizedReport{Vulnerabilities: map[string]models.VulnerabilityDetails{}})

	require.NotNil(t, report.Vulnerabilities["CVE-2026-124709"].CVSSScore)
	assert.Equal(t, 7.5, *report.Vulnerabilities["CVE-2026-124709"].CVSSScore)
	require.NotNil(t, report.Vulnerabilities["CVE-2026-4738"].CVSSScore)
	assert.Equal(t, 9.4, *report.Vulnerabilities["CVE-2026-4738"].CVSSScore)

	got, err := json.Marshal(report.Vulnerabilities["CVE-2026-4738"].CVSS)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"source":"bitnami","version":"4.0","score":9.4},{"source":"julia","version":"4.0","score":9.4}]`, string(got))
	require.NotEmpty(t, report.Vulnerabilities["CVE-2026-124709"].CVSS)
	assert.Equal(t, "3.1", report.Vulnerabilities["CVE-2026-124709"].CVSS[0].Version)
}
