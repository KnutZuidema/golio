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

func TestContentClient_GetContent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		locale    Locale
		wantQuery string
		want      *ContentInfo
		doer      internal.Doer
		wantErr   error
	}{
		{
			name:      "get response with locale",
			locale:    LocaleTurkish,
			wantQuery: "locale=tr-TR",
			want:      &ContentInfo{},
			doer:      mock.NewJSONMockDoer(ContentInfo{}, 200),
		},
		{
			name:      "get response without locale omits query string",
			locale:    "",
			wantQuery: "",
			want:      &ContentInfo{},
			doer:      mock.NewJSONMockDoer(ContentInfo{}, 200),
		},
		{
			name:      "locale query value is escaped",
			locale:    Locale("en-US&foo=bar"),
			wantQuery: "locale=en-US%26foo%3Dbar",
			want:      &ContentInfo{},
			doer:      mock.NewJSONMockDoer(ContentInfo{}, 200),
		},
		{
			name:      "not found",
			locale:    LocaleTurkish,
			wantQuery: "locale=tr-TR",
			wantErr:   api.ErrNotFound,
			doer:      mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(RegionEurope, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&ContentClient{c: client}).GetContent(tt.locale)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "eu.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/val/content/v1/contents", req.URL.Path)
				assert.Equal(t, tt.wantQuery, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}
