package account

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestAccountClient_GetByPUUID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Account
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Account{Puuid: "p1", GameName: "Hide on bush", TagLine: "KR1"},
			doer: mock.NewJSONMockDoer(Account{Puuid: "p1", GameName: "Hide on bush", TagLine: "KR1"}, 200),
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
				got, err := (&Client{c: client}).GetByPUUID("p1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/riot/account/v1/accounts/by-puuid/p1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestAccountClient_GetByRiotID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Account
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Account{Puuid: "p1", GameName: "Faker", TagLine: "KR1"},
			doer: mock.NewJSONMockDoer(Account{Puuid: "p1", GameName: "Faker", TagLine: "KR1"}, 200),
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
				got, err := (&Client{c: client}).GetByRiotID("Faker", "KR1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/riot/account/v1/accounts/by-riot-id/Faker/KR1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestAccountClient_Routing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		region   api.Region
		wantHost string
	}{
		{name: "euw1 routes to europe", region: api.RegionEuropeWest, wantHost: "europe.api.riotgames.com"},
		{name: "na1 routes to americas", region: api.RegionNorthAmerica, wantHost: "americas.api.riotgames.com"},
		{name: "pbe1 routes to americas", region: api.RegionPBE, wantHost: "americas.api.riotgames.com"},
		{name: "kr routes to asia", region: api.RegionKorea, wantHost: "asia.api.riotgames.com"},
		{name: "oc1 routes to asia", region: api.RegionOceania, wantHost: "asia.api.riotgames.com"},
		{name: "sg2 routes to asia", region: api.RegionSouthEastAsia, wantHost: "asia.api.riotgames.com"},
		{name: "tw2 routes to asia", region: api.RegionTaiwan, wantHost: "asia.api.riotgames.com"},
		{name: "vn2 routes to asia", region: api.RegionVietnam, wantHost: "asia.api.riotgames.com"},
		{name: "sea route rewrites to asia", region: api.Region(api.RouteSEA), wantHost: "asia.api.riotgames.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			recorder := mock.NewRecordingDoer(mock.NewJSONMockDoer(Account{}, http.StatusOK))
			client := internal.NewClient(tt.region, "API_KEY", recorder, logrus.StandardLogger())
			ac := &Client{c: client}

			_, err := ac.GetByPUUID("puuid-1")
			require.NoError(t, err)
			_, err = ac.GetByRiotID("game", "tag")
			require.NoError(t, err)

			assert.Equal(t, tt.region, client.Region)
			reqs := recorder.Requests()
			require.Len(t, reqs, 2)
			for _, req := range reqs {
				assert.Equal(t, tt.wantHost, req.URL.Host)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			}
		})
	}
}

func TestAccountClient_ConcurrentRouting(t *testing.T) {
	t.Parallel()
	recorder := mock.NewRecordingDoer(mock.NewJSONMockDoer(Account{}, http.StatusOK))
	client := internal.NewClient(api.RegionSouthEastAsia, "API_KEY", recorder, logrus.StandardLogger())
	ac := &Client{c: client}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err := ac.GetByPUUID("puuid")
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := ac.GetByRiotID("name", "tag")
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, api.RegionSouthEastAsia, client.Region)
	reqs := recorder.Requests()
	require.Len(t, reqs, 20)
	for _, req := range reqs {
		assert.Equal(t, "asia.api.riotgames.com", req.URL.Host)
	}
}
