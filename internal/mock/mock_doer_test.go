package mock

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewJSONMockDoer(t *testing.T) {
	type args struct {
		object interface{}
		code   int
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "construct",
			args: args{
				object: struct {
					Attr int
				}{
					Attr: 1,
				},
				code: 200,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewJSONMockDoer(tt.args.object, tt.args.code)
			if got == nil {
				t.Error("returned nil")
			}
		})
	}
}

func ExampleNewJSONMockDoer() {
	type object struct {
		Attr int
	}
	input := object{
		Attr: 2,
	}
	doer := NewJSONMockDoer(input, 200)
	request, _ := http.NewRequest("GET", "https://example.com", nil)
	response, _ := doer.Do(request)
	var output object
	_ = json.NewDecoder(response.Body).Decode(&output)
	_ = response.Body.Close()
	fmt.Printf("status code: %d, body: %+v\n", response.StatusCode, output)
	// Output: status code: 200, body: {Attr:2}
}

func TestNewStatusMockDoer(t *testing.T) {
	type args struct {
		code int
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "construct",
			args: args{
				code: 200,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewStatusMockDoer(tt.args.code); got == nil {
				t.Error("returned nil")
			}
		})
	}
}

func ExampleNewStatusMockDoer() {
	doer := NewStatusMockDoer(200)
	request, _ := http.NewRequest("GET", "http://example.com", nil)
	response, _ := doer.Do(request)
	if response.Body != nil {
		_ = response.Body.Close()
	}
	fmt.Printf("status code: %d", response.StatusCode)
	// Output: status code: 200
}

func TestNewHeaderMockDoer(t *testing.T) {
	type args struct {
		code    int
		headers http.Header
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "construct",
			args: args{
				code: 200,
				headers: http.Header{
					"key": []string{"value"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewHeaderMockDoer(tt.args.code, tt.args.headers); got == nil {
				t.Error("returned nil")
			}
		})
	}
}

func ExampleNewHeaderMockDoer() {
	doer := NewHeaderMockDoer(200, http.Header{"Content-Type": []string{"application/json"}})
	request, _ := http.NewRequest("GET", "http://example.com", nil)
	response, _ := doer.Do(request)
	if response.Body != nil {
		_ = response.Body.Close()
	}
	fmt.Printf("status code: %d, content-type: %v", response.StatusCode, response.Header.Get("Content-Type"))
	// Output: status code: 200, content-type: application/json
}

func TestDoer_Do(t *testing.T) {
	tests := []struct {
		name    string
		wait    time.Duration
		custom  func(r *http.Request) (*http.Response, error)
		wantErr bool
	}{
		{
			name: "do request",
			wait: time.Second,
		},
		{
			name: "custom",
			custom: func(r *http.Request) (*http.Response, error) {
				return &http.Response{}, nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewStatusMockDoer(200)
			d.Custom = tt.custom
			d.ResponseTime = tt.wait
			before := time.Now()
			got, err := d.Do(&http.Request{})
			after := time.Now()
			if got != nil && got.Body != nil {
				_ = got.Body.Close()
			}
			if after.Sub(before) < tt.wait {
				t.Error("did not wait specified duration")
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("Doer.Do() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.custom != nil && got == nil {
				t.Error("custom function returned nil")
				return
			} else if tt.custom == nil && (got == nil || got.StatusCode != d.Response.StatusCode) {
				t.Errorf("Doer.Do() = %v, want status %d", got, d.Response.StatusCode)
			}
		})
	}
}

func TestFailJSONEncoding_MarshalJSON(t *testing.T) {
	if _, err := json.Marshal(FailJSONEncoding{}); err == nil {
		t.Errorf("should return error")
	}
}

func TestNewRateLimitDoer(t *testing.T) {
	type args struct {
		object interface{}
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "construct",
			args: args{
				object: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewRateLimitDoer(tt.args.object)
			if got == nil {
				t.Fatal("returned nil")
			}
			if r, err := got.Do(nil); err != nil {
				t.Error(err)
			} else {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				if r.StatusCode != http.StatusTooManyRequests {
					t.Errorf("expected status %d, got %d", http.StatusTooManyRequests, r.StatusCode)
				}
			}
			if r, err := got.Do(nil); err != nil {
				t.Error(err)
			} else {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				if r.StatusCode != http.StatusOK {
					t.Errorf("expected status %d, got %d", http.StatusOK, r.StatusCode)
				}
			}
		})
	}
}

func TestNewUnavailableOnceDoer(t *testing.T) {
	type args struct {
		object interface{}
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "construct",
			args: args{
				object: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewUnavailableOnceDoer(tt.args.object)
			if got == nil {
				t.Fatal("returned nil")
			}
			if r, err := got.Do(nil); err != nil {
				t.Error(err)
			} else {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				if r.StatusCode != http.StatusServiceUnavailable {
					t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, r.StatusCode)
				}
			}
			if r, err := got.Do(nil); err != nil {
				t.Error(err)
			} else {
				if r.Body != nil {
					_ = r.Body.Close()
				}
				if r.StatusCode != http.StatusOK {
					t.Errorf("expected status %d, got %d", http.StatusOK, r.StatusCode)
				}
			}
		})
	}
}

func TestNewJSONMockDoer_MarshalError(t *testing.T) {
	doer := NewJSONMockDoer(FailJSONEncoding{}, http.StatusOK)
	req, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
	resp, err := doer.Do(req)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err == nil {
		t.Fatal("expected marshal error, got nil")
	}
}

func TestNewPathJSONMockDoer_MarshalErrorAndNilRequest(t *testing.T) {
	doer := NewPathJSONMockDoer([]PathJSONResponse{
		{PathSuffix: "/bad", Object: FailJSONEncoding{}, Code: http.StatusOK},
		{PathSuffix: "/ok", Object: map[string]int{"v": 1}, Code: http.StatusOK},
	})
	if resp, err := doer.Do(nil); err == nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("expected error for nil request, got nil")
	}
	badReq, _ := http.NewRequest(http.MethodGet, "https://example.com/bad", nil)
	if resp, err := doer.Do(badReq); err == nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("expected marshal error for /bad, got nil")
	}
	okReq, _ := http.NewRequest(http.MethodGet, "https://example.com/ok", nil)
	resp, err := doer.Do(okReq)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]int
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out["v"] != 1 {
		t.Fatalf("expected v=1, got %v", out)
	}
}

func TestMockDoers_ConcurrentSafety(t *testing.T) {
	const workers = 16
	t.Run("json doer", func(t *testing.T) {
		doer := NewJSONMockDoer(map[string]string{"k": "v"}, http.StatusOK)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest(http.MethodGet, "https://example.com/test", nil)
				resp, err := doer.Do(req)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				defer func() { _ = resp.Body.Close() }()
				var out map[string]string
				if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
					t.Errorf("unexpected decode error: %v", err)
					return
				}
				if out["k"] != "v" {
					t.Errorf("unexpected body: %v", out)
				}
			}()
		}
		wg.Wait()
	})

	t.Run("header doer isolation", func(t *testing.T) {
		doer := NewHeaderMockDoer(http.StatusTooManyRequests, http.Header{"Retry-After": []string{"1"}})
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, err := doer.Do(nil)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				if resp.Body != nil {
					_ = resp.Body.Close()
				}
				if got := resp.Header.Get("Retry-After"); got != "1" {
					t.Errorf("expected Retry-After=1, got %q", got)
				}
				resp.Header.Set("Retry-After", "999")
			}()
		}
		wg.Wait()
	})

	t.Run("rate limit doer", func(t *testing.T) {
		doer := NewRateLimitDoer(1)
		var limited atomic.Int32
		var ok atomic.Int32
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, err := doer.Do(nil)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				if resp.Body != nil {
					_ = resp.Body.Close()
				}
				switch resp.StatusCode {
				case http.StatusTooManyRequests:
					limited.Add(1)
				case http.StatusOK:
					ok.Add(1)
				default:
					t.Errorf("unexpected status: %d", resp.StatusCode)
				}
			}()
		}
		wg.Wait()
		if limited.Load() != 1 || ok.Load() != workers-1 {
			t.Fatalf("expected 1 limited and %d ok, got %d limited and %d ok", workers-1, limited.Load(), ok.Load())
		}
	})

	t.Run("unavailable once doer", func(t *testing.T) {
		doer := NewUnavailableOnceDoer(1)
		var unavailable atomic.Int32
		var ok atomic.Int32
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, err := doer.Do(nil)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
					return
				}
				if resp.Body != nil {
					_ = resp.Body.Close()
				}
				switch resp.StatusCode {
				case http.StatusServiceUnavailable:
					unavailable.Add(1)
				case http.StatusOK:
					ok.Add(1)
				default:
					t.Errorf("unexpected status: %d", resp.StatusCode)
				}
			}()
		}
		wg.Wait()
		if unavailable.Load() != 1 || ok.Load() != workers-1 {
			t.Fatalf("expected 1 unavailable and %d ok, got %d unavailable and %d ok", workers-1, unavailable.Load(), ok.Load())
		}
	})
}

func TestRecordingDoer(t *testing.T) {
	var seenBody []byte
	inner := &Doer{
		Custom: func(r *http.Request) (*http.Response, error) {
			if r.Body != nil {
				var err error
				seenBody, err = io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				_ = r.Body.Close()
			}
			return NewStatusMockDoer(http.StatusOK).Do(r)
		},
	}
	recorder := NewRecordingDoer(inner)

	req, err := http.NewRequest(http.MethodPost, "https://euw1.api.riotgames.com/lol/test?foo=bar", bytes.NewBufferString(`{"a":1}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	req.Header.Set("X-Riot-Token", "secret")

	resp, err := recorder.Do(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != nil {
		_ = resp.Body.Close()
	}

	if string(seenBody) != `{"a":1}` {
		t.Fatalf("underlying doer did not receive full body, got %q", string(seenBody))
	}
	if recorder.Count() != 1 {
		t.Fatalf("expected count 1, got %d", recorder.Count())
	}
	last, ok := recorder.LastRequest()
	if !ok {
		t.Fatal("expected last request to exist")
	}
	if last.Method != http.MethodPost {
		t.Errorf("expected POST, got %s", last.Method)
	}
	if last.URL.Host != "euw1.api.riotgames.com" || last.URL.Path != "/lol/test" || last.URL.Query().Get("foo") != "bar" {
		t.Errorf("unexpected URL: %s", last.URL.String())
	}
	if last.Header.Get("X-Riot-Token") != "secret" {
		t.Errorf("unexpected header: %v", last.Header)
	}
	if string(last.Body) != `{"a":1}` {
		t.Errorf("unexpected recorded body: %q", string(last.Body))
	}

	// Mutating returned copies must not affect stored recordings.
	last.Header.Set("X-Riot-Token", "mutated")
	last.Body[0] = 'X'
	last.URL.Path = "/mutated"
	reqs := recorder.Requests()
	if reqs[0].Header.Get("X-Riot-Token") != "secret" || string(reqs[0].Body) != `{"a":1}` || reqs[0].URL.Path != "/lol/test" {
		t.Errorf("recorded request was mutated through returned copy: %+v", reqs[0])
	}

	recorder.Reset()
	if recorder.Count() != 0 {
		t.Fatalf("expected count 0 after reset, got %d", recorder.Count())
	}
	if _, ok := recorder.LastRequest(); ok {
		t.Fatal("expected no last request after reset")
	}

	// Concurrent safety.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _ := http.NewRequest(http.MethodGet, "https://example.com/c", nil)
			rs, err := recorder.Do(r)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if rs.Body != nil {
				_ = rs.Body.Close()
			}
			_ = recorder.Requests()
			_ = recorder.Count()
		}()
	}
	wg.Wait()
	if recorder.Count() != 16 {
		t.Fatalf("expected 16 recorded requests, got %d", recorder.Count())
	}

	// Nil underlying doer returns error.
	nilRec := NewRecordingDoer(nil)
	r, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if rs, err := nilRec.Do(r); err == nil {
		if rs != nil && rs.Body != nil {
			_ = rs.Body.Close()
		}
		t.Fatal("expected error for nil underlying doer")
	}
}
