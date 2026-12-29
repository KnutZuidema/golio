package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio/api"
)

const (
	baseURL           = "api.riotgames.com"
	scheme            = "https"
	apiTokenHeaderKey = "X-Riot-Token"
	maxRateLimitRetry = 3
	defaultRetryAfter = time.Second
)

// Client provides methods for communication with the Riot API.
type Client struct {
	L      log.FieldLogger
	Region api.Region
	APIKey string
	Client Doer
	sleep  func(time.Duration)
}

// NewClient returns a new client.
func NewClient(region api.Region, key string, client Doer, logger log.FieldLogger) *Client {
	return &Client{
		L:      logger,
		Region: region,
		APIKey: key,
		Client: client,
		sleep:  time.Sleep,
	}
}

// WithRoute returns a shallow copy of the client targeting the given route without mutating c.
func (c *Client) WithRoute(route api.Route) *Client {
	cp := *c
	cp.Region = api.Region(route)
	return &cp
}

// Regional returns a shallow copy of the client routed via api.RegionToRoute without mutating c.
// If c.Region has no mapped route (for example, it is already a route), the copy retains c.Region.
func (c *Client) Regional() *Client {
	if route, ok := api.RegionToRoute[c.Region]; ok {
		return c.WithRoute(route)
	}
	cp := *c
	return &cp
}

// GetInto processes a GET request and saves the response body into the given target.
func (c *Client) GetInto(endpoint string, target interface{}, reqOptions ...RequestOption) error {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "GetInto",
			"endpoint": endpoint,
		},
	)
	response, err := c.Get(endpoint, reqOptions...)
	if err != nil {
		logger.Debug(err)
		return err
	}
	if response.Body == nil {
		return fmt.Errorf("no response body")
	}
	defer func() {
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}()
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		logger.Debug(err)
		return err
	}
	return nil
}

// PostInto processes a POST request and saves the response body into the given target.
func (c *Client) PostInto(endpoint string, body, target interface{}, reqOptions ...RequestOption) error {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "PostInto",
			"endpoint": endpoint,
		},
	)
	response, err := c.Post(endpoint, body, reqOptions...)
	if err != nil {
		logger.Debug(err)
		return err
	}
	if response.Body == nil {
		return fmt.Errorf("no response body")
	}
	defer func() {
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}()
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		logger.Debug(err)
		return err
	}
	return nil
}

// Put processes a PUT request.
func (c *Client) Put(endpoint string, body interface{}, reqOptions ...RequestOption) error {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "Put",
			"endpoint": endpoint,
		},
	)
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(body); err != nil {
		logger.Debug(err)
		return err
	}
	response, err := c.DoRequest("PUT", endpoint, buf, reqOptions)
	if err != nil {
		return err
	}
	if response.Body != nil {
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}
	return nil
}

// Get processes a GET request.
func (c *Client) Get(endpoint string, reqOptions ...RequestOption) (*http.Response, error) {
	return c.DoRequest("GET", endpoint, nil, reqOptions)
}

// Post processes a POST request.
func (c *Client) Post(endpoint string, body interface{}, reqOptions ...RequestOption) (*http.Response, error) {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "Post",
			"endpoint": endpoint,
		},
	)
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(body); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return c.DoRequest("POST", endpoint, buf, reqOptions)
}

// DoRequest processes a http.Request and returns the response.
// Rate-Limiting and retrying is handled via the corresponding response headers.
func (c *Client) DoRequest(method, endpoint string, body io.Reader, reqOptions []RequestOption) (*http.Response, error) {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "DoRequest",
			"endpoint": endpoint,
		},
	)
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = io.ReadAll(body)
		if err != nil {
			logger.Debug(err)
			return nil, err
		}
	}
	serviceUnavailableRetried := false
	rateLimitRetries := 0
	for {
		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		request, err := c.NewRequest(method, endpoint, bodyReader, reqOptions...)
		if err != nil {
			logger.Debug(err)
			return nil, err
		}
		response, err := c.Client.Do(request)
		if err != nil {
			logger.Debug(err)
			return nil, err
		}
		if response.StatusCode == http.StatusServiceUnavailable && !serviceUnavailableRetried {
			serviceUnavailableRetried = true
			if response.Body != nil {
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()
			}
			logger.Info("service unavailable, retrying")
			c.sleepDuration(defaultRetryAfter)
			continue
		}
		if response.StatusCode == http.StatusTooManyRequests && rateLimitRetries < maxRateLimitRetry {
			rateLimitRetries++
			wait := parseRetryAfter(response.Header.Get("Retry-After"))
			if response.Body != nil {
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()
			}
			logger.Infof("rate limited, waiting %s", wait)
			c.sleepDuration(wait)
			continue
		}
		if response.StatusCode < 200 || response.StatusCode > 299 {
			if response.Body != nil {
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()
			}
			logger.Debugf("error response: %v", response.Status)
			apiErr, ok := api.StatusToError[response.StatusCode]
			if !ok {
				apiErr = api.Error{
					Message:    "unknown error reason",
					StatusCode: response.StatusCode,
				}
			}
			return nil, apiErr
		}
		return response, nil
	}
}

// NewRequest returns a new http.Request with necessary headers et.
func (c *Client) NewRequest(method, endpoint string, body io.Reader, reqOptions ...RequestOption) (*http.Request, error) {
	logger := c.Logger().WithFields(
		log.Fields{
			"method":   "NewRequest",
			"endpoint": endpoint,
		},
	)
	request, err := http.NewRequest(method, c.buildURL(endpoint), body)
	if err != nil {
		logger.Debug(err)
		return nil, err
	}
	request.Header.Add(apiTokenHeaderKey, c.APIKey)
	request.Header.Add("Accept", "application/json")
	for _, opt := range reqOptions {
		opt(request)
	}
	return request, nil
}

func (c *Client) buildURL(endpoint string) string {
	rawPath, rawQuery, hasQuery := strings.Cut(endpoint, "?")
	if rawPath != "" && !strings.HasPrefix(rawPath, "/") {
		rawPath = "/" + rawPath
	}
	pathVal, escapedPath := escapePath(rawPath)
	u := url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("%s.%s", c.Region, baseURL),
		Path:   pathVal,
	}
	if escapedPath != pathVal {
		u.RawPath = escapedPath
	}
	if hasQuery && rawQuery != "" {
		u.RawQuery = encodeQuery(rawQuery)
	}
	return u.String()
}

func escapePath(rawPath string) (pathVal, escapedPath string) {
	if rawPath == "" {
		return "", ""
	}
	segments := strings.Split(rawPath, "/")
	pathSegs := make([]string, len(segments))
	rawSegs := make([]string, len(segments))
	for i, seg := range segments {
		if strings.Contains(seg, "%") {
			if unescaped, err := url.PathUnescape(seg); err == nil {
				check := url.URL{Path: unescaped, RawPath: seg}
				if check.EscapedPath() == seg {
					pathSegs[i] = unescaped
					rawSegs[i] = seg
					continue
				}
			}
		}
		pathSegs[i] = seg
		rawSegs[i] = url.PathEscape(seg)
	}
	return strings.Join(pathSegs, "/"), strings.Join(rawSegs, "/")
}

func encodeQuery(rawQuery string) string {
	values := url.Values{}
	var bareKeys []string
	for _, part := range strings.Split(rawQuery, "&") {
		if part == "" {
			continue
		}
		key, val, hasVal := strings.Cut(part, "=")
		k, err := url.QueryUnescape(key)
		if err != nil {
			k = key
		}
		if !hasVal {
			bareKeys = append(bareKeys, url.QueryEscape(k))
			continue
		}
		v, err := url.QueryUnescape(val)
		if err != nil {
			v = val
		}
		values.Add(k, v)
	}
	encoded := values.Encode()
	if len(bareKeys) == 0 {
		return encoded
	}
	if encoded == "" {
		return strings.Join(bareKeys, "&")
	}
	return encoded + "&" + strings.Join(bareKeys, "&")
}

func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds <= 0 || int64(seconds) > math.MaxInt64/int64(time.Second) {
		return defaultRetryAfter
	}
	return time.Duration(seconds) * time.Second
}

func (c *Client) sleepDuration(d time.Duration) {
	if c.sleep != nil {
		c.sleep(d)
		return
	}
	time.Sleep(d)
}

// Logger returns a logger with client specific fields set.
func (c *Client) Logger() log.FieldLogger {
	return c.L.WithField("region", c.Region)
}
