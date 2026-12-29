package mock

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
)

type requestDoer interface {
	Do(r *http.Request) (*http.Response, error)
}

// RecordedRequest captures immutable details of an HTTP request sent through a RecordingDoer.
type RecordedRequest struct {
	Method string
	URL    *url.URL
	Header http.Header
	Body   []byte
}

// RecordingDoer wraps another doer and records every outgoing request in a concurrency-safe manner.
// Request bodies are snapshotted and restored so the wrapped doer still reads the full body.
type RecordingDoer struct {
	mu       sync.Mutex
	next     requestDoer
	requests []RecordedRequest
}

// NewRecordingDoer returns a RecordingDoer that records requests before delegating to next.
func NewRecordingDoer(next requestDoer) *RecordingDoer {
	return &RecordingDoer{next: next}
}

// Do snapshots r, restores r.Body for downstream consumption, and delegates to the wrapped doer.
func (rd *RecordingDoer) Do(r *http.Request) (*http.Response, error) {
	rec := RecordedRequest{}
	if r != nil {
		rec.Method = r.Method
		rec.URL = cloneURL(r.URL)
		if r.Header != nil {
			rec.Header = r.Header.Clone()
		}
		if r.Body != nil {
			body, err := io.ReadAll(r.Body)
			_ = r.Body.Close()
			if err != nil {
				return nil, err
			}
			rec.Body = body
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
	}

	rd.mu.Lock()
	rd.requests = append(rd.requests, rec)
	next := rd.next
	rd.mu.Unlock()

	if next == nil {
		return nil, errors.New("recording doer has nil underlying doer")
	}
	return next.Do(r)
}

// Requests returns copies of all recorded requests in call order.
func (rd *RecordingDoer) Requests() []RecordedRequest {
	rd.mu.Lock()
	defer rd.mu.Unlock()
	out := make([]RecordedRequest, len(rd.requests))
	for i, req := range rd.requests {
		out[i] = cloneRecordedRequest(req)
	}
	return out
}

// LastRequest returns a copy of the most recently recorded request, or false if none have been recorded.
func (rd *RecordingDoer) LastRequest() (RecordedRequest, bool) {
	rd.mu.Lock()
	defer rd.mu.Unlock()
	if len(rd.requests) == 0 {
		return RecordedRequest{}, false
	}
	return cloneRecordedRequest(rd.requests[len(rd.requests)-1]), true
}

// Count returns the number of recorded requests.
func (rd *RecordingDoer) Count() int {
	rd.mu.Lock()
	defer rd.mu.Unlock()
	return len(rd.requests)
}

// Reset clears all recorded requests.
func (rd *RecordingDoer) Reset() {
	rd.mu.Lock()
	defer rd.mu.Unlock()
	rd.requests = nil
}

func cloneRecordedRequest(req RecordedRequest) RecordedRequest {
	cp := RecordedRequest{
		Method: req.Method,
		URL:    cloneURL(req.URL),
	}
	if req.Header != nil {
		cp.Header = req.Header.Clone()
	}
	if req.Body != nil {
		cp.Body = make([]byte, len(req.Body))
		copy(cp.Body, req.Body)
	}
	return cp
}

func cloneURL(u *url.URL) *url.URL {
	if u == nil {
		return nil
	}
	cp := *u
	if u.User != nil {
		user := *u.User
		cp.User = &user
	}
	return &cp
}
