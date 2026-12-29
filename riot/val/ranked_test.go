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

func TestRankedClient_GetLeaderboardByActID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Leaderboard
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Leaderboard{},
			doer: mock.NewJSONMockDoer(Leaderboard{}, 200),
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
				got, err := (&RankedClient{c: client}).GetLeaderboardByActID("actId", -1, 0)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "eu.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/val/ranked/v1/leaderboards/by-act/actId", req.URL.Path)
				assert.Equal(t, "size=200&startIndex=0", req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}
