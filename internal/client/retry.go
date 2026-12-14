// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// retryPolicy decides when a request is sent again. A plan over hundreds of
// resources should survive Bitbucket's rate limiting (429) and a restart or
// proxy hiccup (502, 503, 504, connection errors).
type retryPolicy struct {
	maxAttempts   int
	baseDelay     time.Duration
	maxDelay      time.Duration
	maxRetryAfter time.Duration
	// wait sleeps for d or until ctx is done. Tests replace it.
	wait func(ctx context.Context, d time.Duration) error
}

func defaultRetryPolicy() retryPolicy {
	return retryPolicy{
		maxAttempts:   5,
		baseDelay:     500 * time.Millisecond,
		maxDelay:      15 * time.Second,
		maxRetryAfter: time.Minute,
		wait:          sleepContext,
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// next reports whether to try again after attempt, and how long to wait first.
// POST is retried only on 429: creating a default reviewer condition twice
// would create two conditions. resp is nil when err is a transport error.
func (p retryPolicy) next(method string, attempt int, resp *http.Response, err error) (bool, time.Duration) {
	if attempt >= p.maxAttempts {
		return false, 0
	}
	idempotent := method != http.MethodPost
	switch {
	case err != nil:
		// A cancelled or expired context is final.
		if !idempotent || isContextError(err) {
			return false, 0
		}
	case resp.StatusCode == http.StatusTooManyRequests:
		if d, ok := p.retryAfter(resp.Header.Get("Retry-After"), time.Now()); ok {
			return true, d
		}
	case resp.StatusCode == http.StatusBadGateway, resp.StatusCode == http.StatusServiceUnavailable,
		resp.StatusCode == http.StatusGatewayTimeout:
		if !idempotent {
			return false, 0
		}
	default:
		return false, 0
	}
	return true, p.backoff(attempt)
}

// backoff doubles the delay per attempt, capped, with jitter in [d/2, d).
func (p retryPolicy) backoff(attempt int) time.Duration {
	d := p.baseDelay << (attempt - 1)
	if d > p.maxDelay || d <= 0 {
		d = p.maxDelay
	}
	return d/2 + rand.N(d/2+1)
}

// retryAfter parses a Retry-After header: seconds or an HTTP date.
func (p retryPolicy) retryAfter(v string, now time.Time) (time.Duration, bool) {
	if v == "" {
		return 0, false
	}
	var d time.Duration
	if secs, err := strconv.Atoi(v); err == nil {
		d = time.Duration(secs) * time.Second
	} else if t, err := http.ParseTime(v); err == nil {
		d = t.Sub(now)
	} else {
		return 0, false
	}
	if d < 0 {
		d = 0
	}
	if d > p.maxRetryAfter {
		d = p.maxRetryAfter
	}
	return d, true
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
