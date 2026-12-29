package tft

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestTFTStatus_GetPlatformData(t *testing.T) {
	t.Parallel()
	const wireJSON = `{
		"id": "EUW1",
		"name": "Europe West",
		"locales": ["en_GB"],
		"maintenances": [{
			"id": 10,
			"maintenance_status": "in_progress",
			"incident_severity": "info",
			"titles": [{"locale": "en_GB", "content": "Server Maintenance"}],
			"updates": [{
				"id": 11,
				"author": "Riot",
				"publish": true,
				"publish_locations": ["riotstatus", "game"],
				"translations": [{"locale": "en_GB", "content": "Working on it"}],
				"created_at": "2026-01-01T00:00:00Z",
				"updated_at": "2026-01-01T01:00:00Z"
			}],
			"created_at": "2026-01-01T00:00:00Z",
			"archive_at": "2026-01-02T00:00:00Z",
			"updated_at": "2026-01-01T01:00:00Z",
			"platforms": ["windows", "macos"]
		}],
		"incidents": []
	}`
	tests := []struct {
		name    string
		want    *PlatformData
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &PlatformData{
				ID:      "EUW1",
				Name:    "Europe West",
				Locales: []string{"en_GB"},
				Maintenances: []PlatformStatus{{
					ID:                10,
					MaintenanceStatus: "in_progress",
					IncidentSeverity:  "info",
					Titles:            []PlatformContent{{Locale: "en_GB", Content: "Server Maintenance"}},
					Updates: []UpdateContent{{
						ID:               11,
						Author:           "Riot",
						Publish:          true,
						PublishLocations: []string{"riotstatus", "game"},
						Translations:     []PlatformContent{{Locale: "en_GB", Content: "Working on it"}},
						CreatedAt:        "2026-01-01T00:00:00Z",
						UpdatedAt:        "2026-01-01T01:00:00Z",
					}},
					CreatedAt: "2026-01-01T00:00:00Z",
					ArchiveAt: "2026-01-02T00:00:00Z",
					UpdatedAt: "2026-01-01T01:00:00Z",
					Platforms: []string{"windows", "macos"},
				}},
				Incidents: []PlatformStatus{},
			},
			doer: &mock.Doer{
				Custom: func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(wireJSON)),
					}, nil
				},
			},
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&StatusClient{c: client}).GetPlatformData()
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "euw1.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/tft/status/v1/platform-data", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}
