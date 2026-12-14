// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// recordWaits makes the client record retry delays instead of sleeping.
func recordWaits(c *Client) *[]time.Duration {
	var waits []time.Duration
	c.retry.wait = func(ctx context.Context, d time.Duration) error {
		waits = append(waits, d)
		return ctx.Err()
	}
	return &waits
}

func TestRetry429HonoursRetryAfter(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"values":[],"isLastPage":true}`))
	})
	waits := recordWaits(c)
	if _, _, err := c.GetPermission(t.Context(), Scope{ProjectKey: "PROJ"}, Group, "dev"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2", calls.Load())
	}
	if len(*waits) != 1 || (*waits)[0] != 7*time.Second {
		t.Errorf("waits = %v, want [7s]", *waits)
	}
}

func TestRetry503ThenOKOnGet(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"details":{"key":"k"},"enabled":true,"scope":{"type":"PROJECT"}}`))
	})
	waits := recordWaits(c)
	h, err := c.GetHook(t.Context(), Scope{ProjectKey: "PROJ"}, "k")
	if err != nil || !h.Enabled {
		t.Fatalf("GetHook = %+v, %v", h, err)
	}
	if calls.Load() != 2 || len(*waits) != 1 {
		t.Errorf("calls = %d, waits = %v; want 2 calls, 1 wait", calls.Load(), *waits)
	}
}

func TestRetryResendsBody(t *testing.T) {
	var bodies []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		if len(bodies) == 1 {
			w.WriteHeader(http.StatusBadGateway)
		}
	})
	recordWaits(c)
	if err := c.EnableHook(t.Context(), Scope{ProjectKey: "PROJ"}, "k", []byte(`{"n":"2"}`)); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 || bodies[0] != `{"n":"2"}` || bodies[1] != bodies[0] {
		t.Errorf("bodies = %q, want the same body twice", bodies)
	}
}

func TestNoRetryOnPost502(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	})
	waits := recordWaits(c)
	_, err := c.SaveBranchRestriction(t.Context(), Scope{ProjectKey: "PROJ"}, BranchRestriction{Type: RestrictNoDeletes})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("err = %v, want a 502 APIError", err)
	}
	if calls.Load() != 1 || len(*waits) != 0 {
		t.Errorf("calls = %d, waits = %v; want 1 call, no waits", calls.Load(), *waits)
	}
}

func TestRetryPostOn429(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"id":1,"scope":{"type":"PROJECT"}}`))
	})
	recordWaits(c)
	if _, err := c.SaveBranchRestriction(t.Context(), Scope{ProjectKey: "PROJ"}, BranchRestriction{Type: RestrictNoDeletes}); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2", calls.Load())
	}
}

func TestRetryGivesUpAfterMaxAttempts(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusGatewayTimeout)
	})
	recordWaits(c)
	_, err := c.GetHook(t.Context(), Scope{ProjectKey: "PROJ"}, "k")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("err = %v, want a 504 APIError", err)
	}
	if int(calls.Load()) != c.retry.maxAttempts {
		t.Errorf("calls = %d, want %d", calls.Load(), c.retry.maxAttempts)
	}
}

func TestCancelStopsRetries(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	c.retry.baseDelay = time.Hour // only the cancel can end the wait
	c.retry.maxDelay = time.Hour
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err := c.GetHook(ctx, Scope{ProjectKey: "PROJ"}, "k")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if calls.Load() != 1 || time.Since(start) > 5*time.Second {
		t.Errorf("calls = %d after %s; want 1 call, stopped promptly", calls.Load(), time.Since(start))
	}
}

func TestRetryAfterParsing(t *testing.T) {
	p := defaultRetryPolicy()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		v    string
		want time.Duration
		ok   bool
	}{
		{"3", 3 * time.Second, true},
		{"Mon, 14 Dec 2026 12:00:10 GMT", 10 * time.Second, true},
		{"Mon, 14 Dec 2026 11:59:00 GMT", 0, true},
		{"3600", time.Minute, true}, // capped
		{"", 0, false},
		{"soon", 0, false},
	}
	for _, tc := range cases {
		got, ok := p.retryAfter(tc.v, now)
		if got != tc.want || ok != tc.ok {
			t.Errorf("retryAfter(%q) = %s, %v; want %s, %v", tc.v, got, ok, tc.want, tc.ok)
		}
	}
}

func TestBackoffGrowsWithJitter(t *testing.T) {
	p := defaultRetryPolicy()
	for attempt := 1; attempt <= 6; attempt++ {
		full := p.baseDelay << (attempt - 1)
		if full > p.maxDelay {
			full = p.maxDelay
		}
		for range 20 {
			d := p.backoff(attempt)
			if d < full/2 || d > full {
				t.Fatalf("backoff(%d) = %s, want within [%s, %s]", attempt, d, full/2, full)
			}
		}
	}
}

func TestRetryTransportErrorOnGet(t *testing.T) {
	var calls atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			// Drop the connection without an answer.
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("response writer cannot hijack")
				return
			}
			if conn, _, err := hj.Hijack(); err == nil {
				_ = conn.Close()
			}
			return
		}
		_, _ = w.Write([]byte(`{"details":{"key":"k"},"enabled":false,"scope":{"type":"PROJECT"}}`))
	})
	recordWaits(c)
	if _, err := c.GetHook(t.Context(), Scope{ProjectKey: "PROJ"}, "k"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2", calls.Load())
	}
}
