package lor

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestRankedClient_GetMasters(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		region   api.Region
		wantHost string
		want     []*Player
		doer     internal.Doer
		wantErr  error
	}{
		{
			name:     "get response",
			region:   api.RegionEuropeWest,
			wantHost: "europe.api.riotgames.com",
			want: []*Player{
				{Name: "Alice", Rank: 0, LeaguePoints: 250},
				{Name: "Bob", Rank: 1, LeaguePoints: 200},
			},
			doer: &mock.Doer{
				Custom: func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body: io.NopCloser(strings.NewReader(
							`{"players":[{"name":"Alice","rank":0,"lp":250},{"name":"Bob","rank":1,"lp":200}]}`,
						)),
					}, nil
				},
			},
		},
		{
			name:     "empty players list",
			region:   api.RegionNorthAmerica,
			wantHost: "americas.api.riotgames.com",
			want:     []*Player{},
			doer: &mock.Doer{
				Custom: func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"players":[]}`)),
					}, nil
				},
			},
		},
		{
			name:     "sea region routes to sea host",
			region:   api.RegionSouthEastAsia,
			wantHost: "sea.api.riotgames.com",
			want:     []*Player{},
			doer:     mock.NewJSONMockDoer(leaderboardResponse{Players: []*Player{}}, http.StatusOK),
		},
		{
			name:     "unknown error status",
			region:   api.RegionEuropeWest,
			wantHost: "europe.api.riotgames.com",
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
			doer: mock.NewStatusMockDoer(999),
		},
		{
			name:     "not found",
			region:   api.RegionEuropeWest,
			wantHost: "europe.api.riotgames.com",
			wantErr:  api.ErrNotFound,
			doer:     mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(tt.region, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&RankedClient{c: client}).GetMasters()
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, tt.region, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, tt.wantHost, req.URL.Host)
				assert.Equal(t, "/lor/ranked/v1/leaderboards", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestRankedClient_ConcurrentRouting(t *testing.T) {
	t.Parallel()
	recorder := mock.NewRecordingDoer(mock.NewJSONMockDoer(leaderboardResponse{Players: []*Player{}}, http.StatusOK))
	client := internal.NewClient(api.RegionNorthAmerica, "API_KEY", recorder, logrus.StandardLogger())
	rc := &RankedClient{c: client}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := rc.GetMasters()
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, api.RegionNorthAmerica, client.Region)
	reqs := recorder.Requests()
	require.Len(t, reqs, 10)
	for _, req := range reqs {
		assert.Equal(t, "americas.api.riotgames.com", req.URL.Host)
	}
}
