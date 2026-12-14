// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

// Package client is a small REST client for Bitbucket Data Center.
// It only covers the endpoints the provider needs.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one Bitbucket Data Center instance.
type Client struct {
	baseURL   *url.URL
	token     string
	http      *http.Client
	userAgent string
	retry     retryPolicy
}

// New returns a client for serverURL that authenticates with an HTTP access token.
func New(serverURL, token, userAgent string) (*Client, error) {
	if serverURL == "" {
		return nil, errors.New("server URL is empty")
	}
	if token == "" {
		return nil, errors.New("token is empty")
	}
	u, err := url.Parse(strings.TrimRight(serverURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse server URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("server URL must start with http:// or https://, got %q", serverURL)
	}
	return &Client{
		baseURL:   u,
		token:     token,
		http:      &http.Client{Timeout: 60 * time.Second},
		userAgent: userAgent,
		retry:     defaultRetryPolicy(),
	}, nil
}

// APIError is a non-2xx answer from Bitbucket.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Messages   []string
}

func (e *APIError) Error() string {
	msg := strings.Join(e.Messages, "; ")
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("%s %s: %d %s", e.Method, e.Path, e.StatusCode, msg)
}

// IsNotFound reports whether err is a 404 from Bitbucket.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

type errorBody struct {
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// do sends a request and decodes a JSON answer into out when out is not nil.
// Rate limiting (429) and gateway errors are retried; see retry.go.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	u := *c.baseURL
	u.Path = c.baseURL.Path + path
	u.RawQuery = query.Encode()

	var payload []byte
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		payload = buf
	}

	for attempt := 1; ; attempt++ {
		resp, data, err := c.send(ctx, method, u.String(), payload)
		retry, delay := c.retry.next(method, attempt, resp, err)
		if !retry {
			if err != nil {
				return err
			}
			return c.decode(method, path, resp.StatusCode, data, out)
		}
		if err := c.retry.wait(ctx, delay); err != nil {
			return err
		}
	}
}

// send makes one attempt. The body is rebuilt from payload every time.
func (c *Client) send(ctx context.Context, method, rawURL string, payload []byte) (*http.Response, []byte, error) {
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response: %w", err)
	}
	return resp, data, nil
}

// decode turns a final answer into an APIError or decodes it into out.
func (c *Client) decode(method, path string, status int, data []byte, out any) error {
	if status < 200 || status > 299 {
		apiErr := &APIError{StatusCode: status, Method: method, Path: path}
		var eb errorBody
		if json.Unmarshal(data, &eb) == nil {
			for _, e := range eb.Errors {
				apiErr.Messages = append(apiErr.Messages, e.Message)
			}
		}
		return apiErr
	}

	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// page is the paged envelope Bitbucket DC uses for collections.
type page[T any] struct {
	Values        []T  `json:"values"`
	IsLastPage    bool `json:"isLastPage"`
	NextPageStart int  `json:"nextPageStart"`
}

// getAll walks every page of a collection endpoint.
func getAll[T any](ctx context.Context, c *Client, path string, query url.Values) ([]T, error) {
	if query == nil {
		query = url.Values{}
	}
	var all []T
	start := 0
	for {
		q := url.Values{}
		for k, v := range query {
			q[k] = v
		}
		q.Set("start", fmt.Sprint(start))
		q.Set("limit", "100")

		var p page[T]
		if err := c.do(ctx, http.MethodGet, path, q, nil, &p); err != nil {
			return nil, err
		}
		all = append(all, p.Values...)
		if p.IsLastPage || len(p.Values) == 0 {
			return all, nil
		}
		start = p.NextPageStart
	}
}
