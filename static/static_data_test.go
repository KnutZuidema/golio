package static

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestClient_GetSeasons(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		want    []Season
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Season{{}}, 200),
			want: []Season{{}},
		},
		{
			name:    "known error",
			doer:    mock.NewStatusMockDoer(http.StatusForbidden),
			wantErr: api.ErrForbidden,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				got, err := c.GetSeasons()
				assert.Equal(t, tt.wantErr, err)
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
					got, err := c.GetSeasons()
					assert.Nil(t, err)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestClient_GetQueues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		want    []Queue
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Queue{{}}, 200),
			want: []Queue{{}},
		},
		{
			name:    "known error",
			doer:    mock.NewStatusMockDoer(http.StatusForbidden),
			wantErr: api.ErrForbidden,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				got, err := c.GetQueues()
				assert.Equal(t, tt.wantErr, err)
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
					got, err := c.GetQueues()
					assert.Nil(t, err)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestClient_GetMaps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		want    []Map
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Map{{}}, 200),
			want: []Map{{}},
		},
		{
			name:    "known error",
			doer:    mock.NewStatusMockDoer(http.StatusForbidden),
			wantErr: api.ErrForbidden,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				got, err := c.GetMaps()
				assert.Equal(t, tt.wantErr, err)
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
					got, err := c.GetMaps()
					assert.Nil(t, err)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestClient_GetGameModes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		want    []GameMode
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]GameMode{{}}, 200),
			want: []GameMode{{}},
		},
		{
			name:    "known error",
			doer:    mock.NewStatusMockDoer(http.StatusForbidden),
			wantErr: api.ErrForbidden,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				got, err := c.GetGameModes()
				assert.Equal(t, tt.wantErr, err)
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
					got, err := c.GetGameModes()
					assert.Nil(t, err)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestClient_GetGameTypes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doer    internal.Doer
		want    []GameType
		wantErr error
	}{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]GameType{{}}, 200),
			want: []GameType{{}},
		},
		{
			name:    "known error",
			doer:    mock.NewStatusMockDoer(http.StatusForbidden),
			wantErr: api.ErrForbidden,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				got, err := c.GetGameTypes()
				assert.Equal(t, tt.wantErr, err)
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
					got, err := c.GetGameTypes()
					assert.Nil(t, err)
					assert.Equal(t, tt.want, got)
				}
			},
		)
	}
}

func TestClient_GetGameMode(t *testing.T) {
	type test struct {
		name    string
		doer    internal.Doer
		id      string
		want    GameMode
		wantErr error
	}
	tests := []test{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]GameMode{{Mode: "id"}}, 200),
			id:   "id",
			want: GameMode{Mode: "id"},
		},
		{
			name:    "not found",
			doer:    mock.NewJSONMockDoer([]GameMode{}, 200),
			wantErr: api.ErrNotFound,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				client := NewClient(test.doer, log.StandardLogger())
				got, err := client.GetGameMode(test.id)
				assert.Equal(t, test.wantErr, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestClient_GetGameType(t *testing.T) {
	type test struct {
		name    string
		doer    internal.Doer
		id      string
		want    GameType
		wantErr error
	}
	tests := []test{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]GameType{{Type: "id"}}, 200),
			id:   "id",
			want: GameType{Type: "id"},
		},
		{
			name:    "not found",
			doer:    mock.NewJSONMockDoer([]GameType{}, 200),
			wantErr: api.ErrNotFound,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				client := NewClient(test.doer, log.StandardLogger())
				got, err := client.GetGameType(test.id)
				assert.Equal(t, test.wantErr, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestClient_GetMap(t *testing.T) {
	type test struct {
		name    string
		doer    internal.Doer
		id      int
		want    Map
		wantErr error
	}
	tests := []test{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Map{{ID: 1}}, 200),
			id:   1,
			want: Map{ID: 1},
		},
		{
			name:    "not found",
			doer:    mock.NewJSONMockDoer([]Map{}, 200),
			wantErr: api.ErrNotFound,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				client := NewClient(test.doer, log.StandardLogger())
				got, err := client.GetMap(test.id)
				assert.Equal(t, test.wantErr, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestClient_GetQueue(t *testing.T) {
	type test struct {
		name    string
		doer    internal.Doer
		id      int
		want    Queue
		wantErr error
	}
	tests := []test{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Queue{{ID: 1}}, 200),
			id:   1,
			want: Queue{ID: 1},
		},
		{
			name:    "not found",
			doer:    mock.NewJSONMockDoer([]Queue{}, 200),
			wantErr: api.ErrNotFound,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				client := NewClient(test.doer, log.StandardLogger())
				got, err := client.GetQueue(test.id)
				assert.Equal(t, test.wantErr, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestClient_GetSeason(t *testing.T) {
	type test struct {
		name    string
		doer    internal.Doer
		id      int
		want    Season
		wantErr error
	}
	tests := []test{
		{
			name: "get response",
			doer: mock.NewJSONMockDoer([]Season{{ID: 1}}, 200),
			id:   1,
			want: Season{ID: 1},
		},
		{
			name:    "not found",
			doer:    mock.NewJSONMockDoer([]Season{}, 200),
			wantErr: api.ErrNotFound,
		},
		{
			name: "unknown error",
			doer: mock.NewStatusMockDoer(999),
			wantErr: api.Error{
				Message:    "unknown error reason",
				StatusCode: 999,
			},
		},
	}
	for _, test := range tests {
		t.Run(
			test.name, func(t *testing.T) {
				client := NewClient(test.doer, log.StandardLogger())
				got, err := client.GetSeason(test.id)
				assert.Equal(t, test.wantErr, err)
				assert.Equal(t, test.want, got)
			},
		)
	}
}

func TestClient_getInto(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		target  interface{}
		doer    internal.Doer
		wantErr bool
	}{
		{
			name: "fail do",
			doer: &mock.Doer{
				Custom: func(r *http.Request) (*http.Response, error) {
					return nil, fmt.Errorf("error")
				},
			},
			wantErr: true,
		},
		{
			name:    "fail decode",
			target:  struct{}{},
			doer:    mock.NewJSONMockDoer(0, 200),
			wantErr: true,
		},
		{
			name:    "nil response body",
			target:  &[]Season{},
			doer:    mock.NewStatusMockDoer(200),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				c := NewClient(tt.doer, log.StandardLogger())
				err := c.getInto("endpoint", tt.target)
				assert.Equal(t, tt.wantErr, err != nil)
			},
		)
	}
}

func TestClient_ClearCaches(t *testing.T) {
	client := NewClient(http.DefaultClient, log.StandardLogger())
	client.ClearCaches()
}

type trackingBody struct {
	reader *strings.Reader
	closed bool
}

func (b *trackingBody) Read(p []byte) (int, error) { return b.reader.Read(p) }
func (b *trackingBody) Close() error               { b.closed = true; return nil }

func TestClient_getIntoHandlesInvalidURLAndClosesBodies(t *testing.T) {
	t.Parallel()
	c := NewClient(mock.NewStatusMockDoer(200), log.StandardLogger())
	err := c.getInto("://bad\nurl", &[]Season{})
	require.Error(t, err)

	okBody := &trackingBody{reader: strings.NewReader(`[{"id":1,"season":"PRESEASON"}]`)}
	c = NewClient(&mock.Doer{
		Custom: func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: okBody}, nil
		},
	}, log.StandardLogger())
	var seasons []Season
	require.NoError(t, c.getInto(staticDataEndpointSeasons, &seasons))
	assert.True(t, okBody.closed)

	errBody := &trackingBody{reader: strings.NewReader("forbidden")}
	c = NewClient(&mock.Doer{
		Custom: func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusForbidden, Body: errBody}, nil
		},
	}, log.StandardLogger())
	err = c.getInto(staticDataEndpointSeasons, &seasons)
	assert.Equal(t, api.ErrForbidden, err)
	assert.True(t, errBody.closed)
	assert.Equal(t, 0, errBody.reader.Len())
}

func TestClient_ConcurrentCacheAccessAndClear(t *testing.T) {
	t.Parallel()
	var seasonsCalls, queuesCalls, mapsCalls, modesCalls, typesCalls atomic.Int32
	doer := &mock.Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case staticDataEndpointSeasons:
				seasonsCalls.Add(1)
				return mock.NewJSONMockDoer([]Season{{ID: 1}}, http.StatusOK).Do(r)
			case staticDataEndpointQueues:
				queuesCalls.Add(1)
				return mock.NewJSONMockDoer([]Queue{{ID: 2}}, http.StatusOK).Do(r)
			case staticDataEndpointMaps:
				mapsCalls.Add(1)
				return mock.NewJSONMockDoer([]Map{{ID: 3}}, http.StatusOK).Do(r)
			case staticDataEndpointGameModes:
				modesCalls.Add(1)
				return mock.NewJSONMockDoer([]GameMode{{Mode: "CLASSIC"}}, http.StatusOK).Do(r)
			case staticDataEndpointGameTypes:
				typesCalls.Add(1)
				return mock.NewJSONMockDoer([]GameType{{Type: "MATCHED_GAME"}}, http.StatusOK).Do(r)
			default:
				return nil, fmt.Errorf("unexpected endpoint: %s", r.URL.String())
			}
		},
	}

	c := NewClient(doer, log.StandardLogger())

	// Cold cache: concurrent readers of the same key should trigger a single fetch.
	var coldWG sync.WaitGroup
	for i := 0; i < 16; i++ {
		coldWG.Add(1)
		go func() {
			defer coldWG.Done()
			got, err := c.GetSeasons()
			assert.NoError(t, err)
			assert.Equal(t, []Season{{ID: 1}}, got)
		}()
	}
	coldWG.Wait()
	assert.Equal(t, int32(1), seasonsCalls.Load())

	// Mixed concurrent getters + ClearCaches under -race.
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(6)
		go func() { defer wg.Done(); _, err := c.GetSeasons(); assert.NoError(t, err) }()
		go func() { defer wg.Done(); _, err := c.GetQueues(); assert.NoError(t, err) }()
		go func() { defer wg.Done(); _, err := c.GetMaps(); assert.NoError(t, err) }()
		go func() { defer wg.Done(); _, err := c.GetGameModes(); assert.NoError(t, err) }()
		go func() { defer wg.Done(); _, err := c.GetGameTypes(); assert.NoError(t, err) }()
		go func() { defer wg.Done(); c.ClearCaches() }()
	}
	wg.Wait()
}
