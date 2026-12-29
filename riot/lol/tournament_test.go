package lol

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

func TestTournamentClient_CreateCodes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		stub     bool
		wantPath string
		want     []string
		doer     internal.Doer
		wantErr  error
	}{
		{
			name:     "stub response",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/codes",
			want:     []string{"code-1"},
			doer:     mock.NewJSONMockDoer([]string{"code-1"}, 200),
		},
		{
			name:     "live response",
			stub:     false,
			wantPath: "/lol/tournament/v5/codes",
			want:     []string{"code-1"},
			doer:     mock.NewJSONMockDoer([]string{"code-1"}, 200),
		},
		{
			name:     "not found",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/codes",
			wantErr:  api.ErrNotFound,
			doer:     mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	params := &TournamentCodeParameters{TeamSize: 5, MapType: "SUMMONERS_RIFT"}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&TournamentClient{c: client}).CreateCodes(42, 3, params, tt.stub)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, tt.wantPath, req.URL.Path)
				assert.Equal(t, "count=3&tournamentId=42", req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
				assert.JSONEq(t, `{"spectatorType":"","teamSize":5,"pickType":"","mapType":"SUMMONERS_RIFT","metadata":"","enoughPlayers":false}`, string(req.Body))
			},
		)
	}
}

func TestTournamentClient_ListLobbyEvents(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		stub     bool
		wantPath string
		want     *LobbyEventList
		doer     internal.Doer
		wantErr  error
	}{
		{
			name:     "stub response",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/lobby-events/by-code/code",
			want:     &LobbyEventList{},
			doer:     mock.NewJSONMockDoer(LobbyEventList{}, 200),
		},
		{
			name:     "live response",
			stub:     false,
			wantPath: "/lol/tournament/v5/lobby-events/by-code/code",
			want:     &LobbyEventList{},
			doer:     mock.NewJSONMockDoer(LobbyEventList{}, 200),
		},
		{
			name:     "not found",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/lobby-events/by-code/code",
			wantErr:  api.ErrNotFound,
			doer:     mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&TournamentClient{c: client}).ListLobbyEvents("code", tt.stub)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, tt.wantPath, req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestTournamentClient_CreateProvider(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		stub     bool
		wantPath string
		want     int
		doer     internal.Doer
		wantErr  error
	}{
		{
			name:     "stub response",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/providers",
			want:     1,
			doer:     mock.NewJSONMockDoer(1, 200),
		},
		{
			name:     "live response",
			stub:     false,
			wantPath: "/lol/tournament/v5/providers",
			want:     1,
			doer:     mock.NewJSONMockDoer(1, 200),
		},
		{
			name:     "not found",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/providers",
			wantErr:  api.ErrNotFound,
			doer:     mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	params := &ProviderRegistrationParameters{URL: "https://example.com/cb", Region: "EUW"}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&TournamentClient{c: client}).CreateProvider(params, tt.stub)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, tt.wantPath, req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
				assert.JSONEq(t, `{"url":"https://example.com/cb","region":"EUW"}`, string(req.Body))
			},
		)
	}
}

func TestTournamentClient_Create(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		stub     bool
		wantPath string
		want     int
		doer     internal.Doer
		wantErr  error
	}{
		{
			name:     "stub response",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/tournaments",
			want:     1,
			doer:     mock.NewJSONMockDoer(1, 200),
		},
		{
			name:     "live response",
			stub:     false,
			wantPath: "/lol/tournament/v5/tournaments",
			want:     1,
			doer:     mock.NewJSONMockDoer(1, 200),
		},
		{
			name:     "not found",
			stub:     true,
			wantPath: "/lol/tournament-stub/v5/tournaments",
			wantErr:  api.ErrNotFound,
			doer:     mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	params := &TournamentRegistrationParameters{ProviderID: 7, Name: "Cup"}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&TournamentClient{c: client}).Create(params, tt.stub)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, tt.wantPath, req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
				assert.JSONEq(t, `{"providerId":7,"name":"Cup"}`, string(req.Body))
			},
		)
	}
}

func TestTournamentClient_Get(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *Tournament
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &Tournament{},
			doer: mock.NewJSONMockDoer(Tournament{}, 200),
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
				got, err := (&TournamentClient{c: client}).Get("code")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/tournament/v5/codes/code", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestTournamentClient_Update(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewStatusMockDoer(200),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	params := TournamentUpdateParameters{SpectatorType: "ALL", PickType: "TOURNAMENT_DRAFT", MapType: "SUMMONERS_RIFT"}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				err := (&TournamentClient{c: client}).Update("code", params)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodPut, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/tournament/v5/codes/code", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
				assert.JSONEq(t, `{"spectatorType":"ALL","pickType":"TOURNAMENT_DRAFT","allowedParticipants":null,"mapType":"SUMMONERS_RIFT"}`, string(req.Body))
			},
		)
	}
}

func TestTournamentClient_ConcurrentRouting(t *testing.T) {
	t.Parallel()
	recorder := mock.NewRecordingDoer(&mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			switch {
			case r.URL.Path == "/lol/tournament/v5/codes" && r.Method == http.MethodPost:
				return mock.NewJSONMockDoer([]string{"c1"}, http.StatusOK).Do(r)
			case r.URL.Path == "/lol/tournament/v5/lobby-events/by-code/c1":
				return mock.NewJSONMockDoer(LobbyEventList{}, http.StatusOK).Do(r)
			case r.URL.Path == "/lol/tournament/v5/providers", r.URL.Path == "/lol/tournament/v5/tournaments":
				return mock.NewJSONMockDoer(1, http.StatusOK).Do(r)
			case r.URL.Path == "/lol/tournament/v5/codes/c1" && r.Method == http.MethodGet:
				return mock.NewJSONMockDoer(Tournament{}, http.StatusOK).Do(r)
			default:
				return mock.NewStatusMockDoer(http.StatusOK).Do(r)
			}
		},
	})
	client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
	tc := &TournamentClient{c: client}

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(6)
		go func() {
			defer wg.Done()
			_, err := tc.CreateCodes(1, 1, &TournamentCodeParameters{}, false)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := tc.ListLobbyEvents("c1", false)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := tc.CreateProvider(&ProviderRegistrationParameters{}, false)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := tc.Create(&TournamentRegistrationParameters{}, false)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := tc.Get("c1")
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			err := tc.Update("c1", TournamentUpdateParameters{})
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, api.RegionEuropeWest, client.Region)
	reqs := recorder.Requests()
	require.Len(t, reqs, 30)
	for _, req := range reqs {
		assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
	}
}
