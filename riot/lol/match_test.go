package lol

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestMatchClient_List(t *testing.T) {
	t.Parallel()
	startTime := time.Unix(1700000000, 0)
	endTime := startTime.Add(time.Hour)
	queue := 420
	tests := []struct {
		name    string
		options []*MatchListOptions
		want    []string
		wantQ   string
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response with options",
			options: []*MatchListOptions{{
				Queue:     &queue,
				Type:      "ranked",
				StartTime: startTime,
				EndTime:   endTime,
			}},
			want:  []string{"EUW1_1"},
			wantQ: "count=20&endTime=1700003600&queue=420&start=0&startTime=1700000000&type=ranked",
			doer:  mock.NewJSONMockDoer([]string{"EUW1_1"}, 200),
		},
		{
			name:    "nil option is ignored",
			options: []*MatchListOptions{nil},
			want:    []string{},
			wantQ:   "count=20&start=0",
			doer:    mock.NewJSONMockDoer([]string{}, 200),
		},
		{
			name:    "not found",
			wantQ:   "count=20&start=0",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).List("puuid-1", 0, 20, tt.options...)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/by-puuid/puuid-1/ids", req.URL.Path)
				assert.Equal(t, tt.wantQ, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_ListStream(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		makeOpts  func() []*MatchListOptions
		wantCount int
		wantQ     string
		wantErr   error
	}{
		{
			name: "paginates with queue option",
			makeOpts: func() []*MatchListOptions {
				queue := 420
				return []*MatchListOptions{{
					Queue: &queue,
					Type:  "ranked",
				}}
			},
			wantCount: 100,
			wantQ:     "count=100&queue=420&start=0&type=ranked",
		},
		{
			name: "nil queue does not panic",
			makeOpts: func() []*MatchListOptions {
				return []*MatchListOptions{{
					Queue: nil,
					Type:  "normal",
				}}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0&type=normal",
		},
		{
			name: "nil option does not panic",
			makeOpts: func() []*MatchListOptions {
				return []*MatchListOptions{nil}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0",
		},
		{
			name: "multiple options read each entry",
			makeOpts: func() []*MatchListOptions {
				secondQueue := 450
				return []*MatchListOptions{
					{Queue: nil, Type: "ranked"},
					{Queue: &secondQueue, Type: "aram"},
				}
			},
			wantCount: 100,
			wantQ:     "count=100&start=0&type=ranked",
		},
		{
			name:      "no options",
			makeOpts:  func() []*MatchListOptions { return nil },
			wantCount: 100,
			wantQ:     "count=100&start=0",
		},
		{
			name: "not found",
			makeOpts: func() []*MatchListOptions {
				queue := 420
				return []*MatchListOptions{{Queue: &queue}}
			},
			wantQ:   "count=100&queue=420&start=0",
			wantErr: api.ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				var doer internal.Doer
				if tt.wantErr != nil {
					doer = mock.NewStatusMockDoer(http.StatusNotFound)
				} else {
					var mu sync.Mutex
					page := 0
					doer = &mock.Doer{
						Custom: func(r *http.Request) (*http.Response, error) {
							mu.Lock()
							curr := page
							page++
							mu.Unlock()
							if curr == 0 {
								return mock.NewJSONMockDoer(make([]string, 100), 200).Do(r)
							}
							return mock.NewJSONMockDoer([]string{}, 200).Do(r)
						},
					}
				}
				recorder := mock.NewRecordingDoer(doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				opts := tt.makeOpts()
				var origQueuePtr *int
				if len(opts) > 0 && opts[0] != nil {
					origQueuePtr = opts[0].Queue
				}

				got := (&MatchClient{c: client}).ListStream("puuid-1", opts...)
				if len(opts) > 0 && opts[0] != nil {
					// Pointer identity on the caller's struct must not change.
					assert.Same(t, origQueuePtr, opts[0].Queue)
					// Mutate caller options after ListStream returns to verify isolation under -race.
					opts[0].Type = "mutated"
					if opts[0].Queue != nil {
						*opts[0].Queue = 999
					}
				}

				count := 0
				var gotErr error
				for res := range got {
					if res.Error != nil {
						gotErr = res.Error
						break
					}
					count++
				}
				if tt.wantErr != nil {
					require.Equal(t, tt.wantErr, gotErr)
				} else {
					require.NoError(t, gotErr)
					assert.Equal(t, tt.wantCount, count)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				reqs := recorder.Requests()
				require.NotEmpty(t, reqs)
				assert.Equal(t, http.MethodGet, reqs[0].Method)
				assert.Equal(t, "europe.api.riotgames.com", reqs[0].URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/by-puuid/puuid-1/ids", reqs[0].URL.Path)
				assert.Equal(t, tt.wantQ, reqs[0].URL.RawQuery)
				assert.Equal(t, "API_KEY", reqs[0].Header.Get("X-Riot-Token"))
				if tt.wantErr == nil {
					require.Len(t, reqs, 2)
					assert.Contains(t, reqs[1].URL.RawQuery, "start=100")
					assert.NotContains(t, reqs[1].URL.RawQuery, "mutated")
					assert.NotContains(t, reqs[1].URL.RawQuery, "queue=999")
				}
			},
		)
	}
}

func TestMatchClient_Get(t *testing.T) {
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
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&MatchClient{c: client}).Get("EUW1_1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/EUW1_1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_GetTimeline(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *MatchTimeline
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &MatchTimeline{},
			doer: mock.NewJSONMockDoer(MatchTimeline{}, 200),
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
				got, err := (&MatchClient{c: client}).GetTimeline("EUW1_1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				assert.Equal(t, api.RegionEuropeWest, client.Region)
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "europe.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/match/v5/matches/EUW1_1/timeline", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestMatchClient_ConcurrentRouting(t *testing.T) {
	t.Parallel()
	recorder := mock.NewRecordingDoer(&mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/lol/match/v5/matches/by-puuid/puuid/ids" {
				return mock.NewJSONMockDoer([]string{"EUW1_1"}, http.StatusOK).Do(r)
			}
			return mock.NewJSONMockDoer(Match{}, http.StatusOK).Do(r)
		},
	})
	client := internal.NewClient(api.RegionNorthAmerica, "API_KEY", recorder, logrus.StandardLogger())
	mc := &MatchClient{c: client}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			_, err := mc.Get("NA1_1")
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := mc.List("puuid", 0, 10)
			assert.NoError(t, err)
		}()
		go func() {
			defer wg.Done()
			_, err := mc.GetTimeline("NA1_1")
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, api.RegionNorthAmerica, client.Region)
	reqs := recorder.Requests()
	require.Len(t, reqs, 30)
	for _, req := range reqs {
		assert.Equal(t, "americas.api.riotgames.com", req.URL.Host)
	}
}
