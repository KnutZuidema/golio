package mock

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Doer is an implementation of the Doer interface for testing purposes which always returns the set response
// attribute
type Doer struct {
	mu           sync.Mutex
	Response     http.Response
	ResponseBody *ResponseBody
	ResponseTime time.Duration
	Custom       func(r *http.Request) (*http.Response, error)
}

// NewJSONMockDoer constructs a new MockDoer with the json representation of an object as body and the given status code.
// If object fails JSON marshaling, Do returns the marshal error.
func NewJSONMockDoer(object interface{}, code int) *Doer {
	buffer, err := json.Marshal(object)
	if err != nil {
		return &Doer{
			Custom: func(_ *http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("marshal mock JSON response: %w", err)
			},
		}
	}
	body := ResponseBody{
		Content: buffer,
	}
	return &Doer{
		Response: http.Response{
			Body:       &body,
			StatusCode: code,
		},
		ResponseBody: &body,
	}
}

// PathJSONResponse maps a request path suffix to a JSON response body and HTTP status code.
type PathJSONResponse struct {
	PathSuffix string
	Object     interface{}
	Code       int
}

// NewPathJSONMockDoer constructs a new MockDoer with the json representation of an
// object as body and the given status code for the given path(s).
// If a matched object fails JSON marshaling, Do returns the marshal error.
func NewPathJSONMockDoer(pathResponses []PathJSONResponse) *Doer {
	return &Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if r == nil || r.URL == nil {
				return nil, errors.New("request or URL is nil")
			}
			for _, pathResponse := range pathResponses {
				if strings.HasSuffix(r.URL.Path, pathResponse.PathSuffix) {
					buffer, err := json.Marshal(pathResponse.Object)
					if err != nil {
						return nil, fmt.Errorf("marshal mock JSON response for path %q: %w", pathResponse.PathSuffix, err)
					}
					body := ResponseBody{
						Content: buffer,
					}
					return &http.Response{
						Body:       &body,
						StatusCode: pathResponse.Code,
					}, nil
				}
			}
			return nil, errors.New("not found")
		},
	}
}

// NewStatusMockDoer constructs a new MockDoer with the given status code
func NewStatusMockDoer(code int) *Doer {
	return &Doer{
		Response: http.Response{
			StatusCode: code,
		},
	}
}

// NewHeaderMockDoer constructs a new MockDoer with the given headers and status code
func NewHeaderMockDoer(code int, headers http.Header) *Doer {
	return &Doer{
		Response: http.Response{
			StatusCode: code,
			Header:     headers,
		},
	}
}

// Do returns the set HTTP response attribute after waiting for the specified amount of time
// if a custom function is specified it is used instead
func (d *Doer) Do(r *http.Request) (*http.Response, error) {
	d.mu.Lock()
	custom := d.Custom
	wait := d.ResponseTime
	var respCopy http.Response
	hasBody := d.ResponseBody != nil
	if hasBody {
		respCopy = d.Response
		if d.Response.Header != nil {
			respCopy.Header = d.Response.Header.Clone()
		}
		content := make([]byte, len(d.ResponseBody.Content))
		copy(content, d.ResponseBody.Content)
		respCopy.Body = &ResponseBody{Content: content}
	}
	d.mu.Unlock()

	if custom != nil {
		return custom(r)
	}
	if wait > 0 {
		timer := time.NewTimer(wait)
		<-timer.C
	}
	if hasBody {
		return &respCopy, nil
	}
	return &d.Response, nil
}

// FailJSONEncoding is a type that will return an error when trying to encode using the json package
type FailJSONEncoding struct{}

// MarshalJSON implements the json.Marshaler interface
func (f FailJSONEncoding) MarshalJSON() ([]byte, error) {
	return nil, fmt.Errorf("error")
}

// NewRateLimitDoer returns a Doer which returns a 429 Too Many Requests error on the first request
// and the given object on subsequent requests.
func NewRateLimitDoer(object interface{}) *Doer {
	var calls atomic.Int32
	return &Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if calls.Add(1) > 1 {
				return NewJSONMockDoer(object, http.StatusOK).Do(r)
			}
			return NewHeaderMockDoer(http.StatusTooManyRequests, http.Header{
				"Retry-After": []string{"1"},
			}).Do(r)
		},
	}
}

// NewUnavailableOnceDoer returns a Doer which will return a 503 Service Unavailable error on the first
// request and the given object on subsequent requests.
func NewUnavailableOnceDoer(object interface{}) *Doer {
	var calls atomic.Int32
	return &Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if calls.Add(1) > 1 {
				return NewJSONMockDoer(object, http.StatusOK).Do(r)
			}
			return NewStatusMockDoer(http.StatusServiceUnavailable).Do(r)
		},
	}
}
