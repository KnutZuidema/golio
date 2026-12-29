package internal

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestClient_DoRequest(t *testing.T) {
	t.Parallel()
	type args struct {
		method   string
		endpoint string
		body     io.Reader
	}
	tests := []struct {
		name    string
		args    args
		doer    Doer
		wantErr bool
	}{
		{
			name: "invalid method",
			args: args{
				method: "a\nb c",
			},
			doer:    mock.NewStatusMockDoer(200),
			wantErr: true,
		},
		{
			name: "error doer",
			args: args{
				method: "GET",
			},
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
		{
			name: "fail second try",
			args: args{
				method: "GET",
			},
			doer:    failOnSecondDoer(),
			wantErr: true,
		},
		{
			name: "invalid retry header",
			args: args{
				method: "GET",
			},
			doer: mock.NewHeaderMockDoer(
				http.StatusTooManyRequests, http.Header{
					"Retry-After": []string{"abc"},
				},
			),
			wantErr: true,
		},
		{
			name: "invalid status",
			args: args{
				method: "GET",
			},
			doer:    mock.NewStatusMockDoer(199),
			wantErr: true,
		},
		{
			name: "rate limited",
			args: args{
				method: "GET",
			},
			doer: mock.NewRateLimitDoer(1),
		},
		{
			name: "service unavailable",
			args: args{
				method: "GET",
			},
			doer: mock.NewUnavailableOnceDoer(1),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(api.RegionEuropeNorthEast, "", tt.doer, logrus.StandardLogger())
				c.sleep = func(time.Duration) {}
				resp, err := c.DoRequest(tt.args.method, tt.args.endpoint, tt.args.body, nil)
				if resp != nil && resp.Body != nil {
					_ = resp.Body.Close()
				}
				assert.Equal(t, err != nil, tt.wantErr)
			},
		)
	}
}

func TestClient_GetInto(t *testing.T) {
	tests := []struct {
		name    string
		target  interface{}
		doer    Doer
		wantErr bool
	}{
		{
			name:    "fail decode",
			target:  struct{}{},
			doer:    mock.NewJSONMockDoer(0, 200),
			wantErr: true,
		},
		{
			name: "fail request",
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
		{
			name:    "nil response body",
			target:  new(int),
			doer:    mock.NewStatusMockDoer(200),
			wantErr: true,
		},
		{
			name:   "succeed",
			target: new(int),
			doer:   mock.NewJSONMockDoer(1, 200),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(api.RegionOceania, "API_KEY", tt.doer, logrus.StandardLogger())
				err := c.GetInto("endpoint", tt.target)
				assert.Equal(t, tt.wantErr, err != nil)
			},
		)
	}
}

func TestClient_PostInto(t *testing.T) {
	tests := []struct {
		name    string
		target  interface{}
		doer    Doer
		wantErr bool
	}{
		{
			name:    "fail decode",
			target:  struct{}{},
			doer:    mock.NewJSONMockDoer(0, 200),
			wantErr: true,
		},
		{
			name: "fail request",
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
		{
			name:    "nil response body",
			target:  new(int),
			doer:    mock.NewStatusMockDoer(200),
			wantErr: true,
		},
		{
			name:   "succeed",
			target: new(int),
			doer:   mock.NewJSONMockDoer(1, 200),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(api.RegionOceania, "API_KEY", tt.doer, logrus.StandardLogger())
				err := c.PostInto("endpoint", struct{}{}, tt.target)
				assert.Equal(t, tt.wantErr, err != nil)
			},
		)
	}
}

func TestClient_Post(t *testing.T) {
	tests := []struct {
		name    string
		target  interface{}
		doer    Doer
		wantErr bool
	}{
		{
			name:    "fail encode",
			target:  mock.FailJSONEncoding{},
			doer:    mock.NewJSONMockDoer(0, 200),
			wantErr: true,
		},
		{
			name: "fail request",
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(api.RegionOceania, "API_KEY", tt.doer, logrus.StandardLogger())
				resp, err := c.Post("endpoint", tt.target)
				if resp != nil && resp.Body != nil {
					_ = resp.Body.Close()
				}
				assert.Equal(t, tt.wantErr, err != nil)
			},
		)
	}
}

func TestClient_Put(t *testing.T) {
	tests := []struct {
		name    string
		target  interface{}
		doer    Doer
		wantErr bool
	}{
		{
			name:    "fail encode",
			target:  mock.FailJSONEncoding{},
			doer:    mock.NewJSONMockDoer(0, 200),
			wantErr: true,
		},
		{
			name: "fail request",
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(api.RegionOceania, "API_KEY", tt.doer, logrus.StandardLogger())
				err := c.Put("endpoint", tt.target)
				assert.Equal(t, tt.wantErr, err != nil)
			},
		)
	}
}

func failOnSecondDoer() Doer {
	count := 0
	return &mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if count == 0 {
				count++
				return mock.NewStatusMockDoer(http.StatusServiceUnavailable).Do(r)
			}
			return nil, fmt.Errorf("error")
		},
	}
}

type trackingReadCloser struct {
	reader *strings.Reader
	closed bool
}

func newTrackingReadCloser(content string) *trackingReadCloser {
	return &trackingReadCloser{reader: strings.NewReader(content)}
}

func (b *trackingReadCloser) Read(p []byte) (int, error) {
	return b.reader.Read(p)
}

func (b *trackingReadCloser) Close() error {
	b.closed = true
	return nil
}

func (b *trackingReadCloser) drained() bool {
	return b.reader.Len() == 0
}

func TestClient_RetryReplaysBodyAndClosesResponses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		statusCode int
		headers    http.Header
	}{
		{
			name:       "service unavailable",
			statusCode: http.StatusServiceUnavailable,
		},
		{
			name:       "rate limited",
			statusCode: http.StatusTooManyRequests,
			headers:    http.Header{"Retry-After": []string{"2"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var bodies []*trackingReadCloser
			var sleeps []time.Duration
			attempt := 0
			recorder := mock.NewRecordingDoer(&mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					attempt++
					if attempt == 1 {
						body := newTrackingReadCloser("retry me")
						bodies = append(bodies, body)
						return &http.Response{
							StatusCode: tt.statusCode,
							Header:     tt.headers,
							Body:       body,
						}, nil
					}
					body := newTrackingReadCloser(`{"ok":true}`)
					bodies = append(bodies, body)
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       body,
					}, nil
				},
			})

			c := NewClient(api.RegionEuropeWest, "KEY", recorder, logrus.StandardLogger())
			c.sleep = func(d time.Duration) { sleeps = append(sleeps, d) }

			payload := map[string]string{"hello": "world"}
			var target map[string]bool
			err := c.PostInto("/test", payload, &target)
			require.NoError(t, err)
			assert.Equal(t, map[string]bool{"ok": true}, target)
			require.Len(t, sleeps, 1)
			if tt.statusCode == http.StatusTooManyRequests {
				assert.Equal(t, 2*time.Second, sleeps[0])
			} else {
				assert.Equal(t, defaultRetryAfter, sleeps[0])
			}
			reqs := recorder.Requests()
			require.Len(t, reqs, 2)
			assert.Equal(t, "{\"hello\":\"world\"}\n", string(reqs[0].Body))
			assert.Equal(t, "{\"hello\":\"world\"}\n", string(reqs[1].Body))
			for i, b := range bodies {
				assert.True(t, b.drained(), "body %d should be drained", i)
				assert.True(t, b.closed, "body %d should be closed", i)
			}

			// Also verify Put replays body and closes response body on success.
			attempt = 0
			bodies = nil
			recorder.Reset()
			err = c.Put("/test", payload)
			require.NoError(t, err)
			reqs = recorder.Requests()
			require.Len(t, reqs, 2)
			assert.Equal(t, "{\"hello\":\"world\"}\n", string(reqs[0].Body))
			assert.Equal(t, "{\"hello\":\"world\"}\n", string(reqs[1].Body))
			for i, b := range bodies {
				assert.True(t, b.drained(), "put body %d should be drained", i)
				assert.True(t, b.closed, "put body %d should be closed", i)
			}
		})
	}
}

func TestClient_RateLimitRetryCapAndRetryAfterFallback(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		retryAfter string
		setHeader  bool
		wantSleep  time.Duration
	}{
		{name: "missing header", setHeader: false, wantSleep: defaultRetryAfter},
		{name: "empty header", setHeader: true, retryAfter: "", wantSleep: defaultRetryAfter},
		{name: "non-integer header", setHeader: true, retryAfter: "abc", wantSleep: defaultRetryAfter},
		{name: "zero header", setHeader: true, retryAfter: "0", wantSleep: defaultRetryAfter},
		{name: "negative header", setHeader: true, retryAfter: "-3", wantSleep: defaultRetryAfter},
		{name: "overflow header", setHeader: true, retryAfter: "9999999999999999999", wantSleep: defaultRetryAfter},
		{name: "positive header", setHeader: true, retryAfter: "4", wantSleep: 4 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var bodies []*trackingReadCloser
			var sleeps []time.Duration
			doer := &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					headers := http.Header{}
					if tt.setHeader {
						headers.Set("Retry-After", tt.retryAfter)
					}
					body := newTrackingReadCloser("limited")
					bodies = append(bodies, body)
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header:     headers,
						Body:       body,
					}, nil
				},
			}

			c := NewClient(api.RegionEuropeWest, "KEY", doer, logrus.StandardLogger())
			c.sleep = func(d time.Duration) { sleeps = append(sleeps, d) }

			resp, err := c.Get("/test")
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			assert.Nil(t, resp)
			assert.Equal(t, api.ErrRateLimitExceeded, err)
			require.Len(t, bodies, maxRateLimitRetry+1)
			require.Len(t, sleeps, maxRateLimitRetry)
			for _, d := range sleeps {
				assert.Equal(t, tt.wantSleep, d)
			}
			for i, b := range bodies {
				assert.True(t, b.drained(), "body %d should be drained", i)
				assert.True(t, b.closed, "body %d should be closed", i)
			}
		})
	}
}

func TestClient_DoRequestClosesErrorAndRepeated503Bodies(t *testing.T) {
	t.Parallel()
	var bodies []*trackingReadCloser
	doer := &mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			body := newTrackingReadCloser("unavailable")
			bodies = append(bodies, body)
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Body:       body,
			}, nil
		},
	}
	c := NewClient(api.RegionNorthAmerica, "KEY", doer, logrus.StandardLogger())
	c.sleep = func(time.Duration) {}

	resp, err := c.Get("/test")
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	assert.Nil(t, resp)
	assert.Equal(t, api.ErrServiceUnavailable, err)
	require.Len(t, bodies, 2)
	for i, b := range bodies {
		assert.True(t, b.drained(), "body %d should be drained", i)
		assert.True(t, b.closed, "body %d should be closed", i)
	}
}

func TestClient_NewRequestURLEscaping(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		endpoint string
		wantURL  string
	}{
		{
			name:     "empty endpoint",
			endpoint: "",
			wantURL:  "https://euw1.api.riotgames.com",
		},
		{
			name:     "missing leading slash",
			endpoint: "endpoint",
			wantURL:  "https://euw1.api.riotgames.com/endpoint",
		},
		{
			name:     "plain path",
			endpoint: "/lol/status/v3/shard-data",
			wantURL:  "https://euw1.api.riotgames.com/lol/status/v3/shard-data",
		},
		{
			name:     "spaces and hash in path segments",
			endpoint: "/riot/account/v1/accounts/by-riot-id/Hide on bush/EUW#1",
			wantURL:  "https://euw1.api.riotgames.com/riot/account/v1/accounts/by-riot-id/Hide%20on%20bush/EUW%231",
		},
		{
			name:     "pre-escaped slash not double-escaped",
			endpoint: "/riot/account/v1/accounts/by-riot-id/foo%2Fbar/TAG",
			wantURL:  "https://euw1.api.riotgames.com/riot/account/v1/accounts/by-riot-id/foo%2Fbar/TAG",
		},
		{
			name:     "literal percent in path",
			endpoint: "/lol/summoner/v4/summoners/by-name/100%",
			wantURL:  "https://euw1.api.riotgames.com/lol/summoner/v4/summoners/by-name/100%25",
		},
		{
			name:     "query params escaped and sorted",
			endpoint: "/lol/match/v5/matches/by-puuid/abc/ids?start=0&count=20&type=ranked solo",
			wantURL:  "https://euw1.api.riotgames.com/lol/match/v5/matches/by-puuid/abc/ids?count=20&start=0&type=ranked+solo",
		},
		{
			name:     "pre-escaped query value not double-escaped",
			endpoint: "/lol/match/v5/matches/by-puuid/abc/ids?type=a%26b",
			wantURL:  "https://euw1.api.riotgames.com/lol/match/v5/matches/by-puuid/abc/ids?type=a%26b",
		},
		{
			name:     "bare query key preserved",
			endpoint: "/val/content/v1/contents?tr-TR",
			wantURL:  "https://euw1.api.riotgames.com/val/content/v1/contents?tr-TR",
		},
	}
	c := NewClient(api.RegionEuropeWest, "KEY", mock.NewStatusMockDoer(200), logrus.StandardLogger())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := c.NewRequest(http.MethodGet, tt.endpoint, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.wantURL, req.URL.String())
		})
	}
}

func TestClient_WithRouteAndRegionalAreImmutable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		region     api.Region
		wantRegion api.Region
	}{
		{
			name:       "platform region maps to route",
			region:     api.RegionEuropeWest,
			wantRegion: api.Region(api.RouteEurope),
		},
		{
			name:       "pbe maps to americas",
			region:     api.RegionPBE,
			wantRegion: api.Region(api.RouteAmericas),
		},
		{
			name:       "sea platform maps to sea route",
			region:     api.RegionSouthEastAsia,
			wantRegion: api.Region(api.RouteSEA),
		},
		{
			name:       "already routed value is retained",
			region:     api.Region(api.RouteAsia),
			wantRegion: api.Region(api.RouteAsia),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			base := NewClient(tt.region, "KEY", mock.NewStatusMockDoer(200), logrus.StandardLogger())

			regional := base.Regional()
			assert.NotSame(t, base, regional)
			assert.Equal(t, tt.region, base.Region)
			assert.Equal(t, tt.wantRegion, regional.Region)

			overridden := base.WithRoute(api.RouteAsia)
			assert.NotSame(t, base, overridden)
			assert.Equal(t, tt.region, base.Region)
			assert.Equal(t, api.Region(api.RouteAsia), overridden.Region)
		})
	}
}
