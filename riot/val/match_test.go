package val

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestMatchClient_GetMatchByID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Match
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Match{},
			doer: mock.NewJSONMockDoer(Match{}, 200),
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
				client := internal.NewClient(RegionEurope, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).GetMatchByID("match-id")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "eu.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/val/match/v1/matches/match-id", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_GetMatchListByPUUID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *MatchList
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &MatchList{},
			doer: mock.NewJSONMockDoer(MatchList{}, 200),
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
				client := internal.NewClient(RegionEurope, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).GetMatchListByPUUID("puuid")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "eu.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/val/match/v1/matchlists/by-puuid/puuid", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_GetRecentMatchesByQueue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *RecentMatches
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &RecentMatches{},
			doer: mock.NewJSONMockDoer(RecentMatches{}, 200),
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
				client := internal.NewClient(RegionEurope, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).GetRecentMatchesByQueue("queue")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "eu.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/val/match/v1/recent-matches/by-queue/queue", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}
