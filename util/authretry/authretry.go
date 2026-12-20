// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

// Package authretry provides retry logic for transient errors encountered
// during auth key generation (OAuth token fetch, WIF token exchange).
package authretry

import (
	"context"
	"errors"
	"github.com/metacubex/http"
	"log"
	"time"

	tsclient "github.com/metacubex/tailscale/client/tailscale"
	"github.com/metacubex/tailscale/tempfork/oauth2"
	"github.com/metacubex/tailscale/util/backoff"
)

// RetryOnTransientFailure calls fn up to attempts times, retrying transient
// errors with exponential backoff. Values <= 1 call fn exactly once.
func RetryOnTransientFailure(ctx context.Context, name string, attempts int, fn func() (string, error)) (string, error) {
	if attempts < 1 {
		attempts = 1
	}
	var bo *backoff.Backoff
	if attempts > 1 {
		bo = backoff.NewBackoff(name, log.Printf, 30*time.Second, backoff.WithInitialBackoff(1*time.Second))
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		result, err := fn()
		if err == nil {
			return result, nil
		}
		lastErr = err
		if i == attempts-1 || !isRetriableError(err) {
			return "", err
		}
		log.Printf("%s: transient error (attempt %d/%d), retrying: %v", name, i+1, attempts, err)
		bo.BackOff(ctx, err)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", lastErr
}

// isRetriableError reports whether err is a transient error that may succeed on
// retry: e.g., any 5xx status (from either tsclient.ErrResponse or *oauth2.RetrieveError),
// or context.DeadlineExceeded.
//
// TODO(mpminardi): add-in handling for 429 if / when these are returned from the upstream
// endpoints that are hit in the auth exchange flows.
func isRetriableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var errResp tsclient.ErrResponse
	if ok := errors.As(err, &errResp); ok {
		return errResp.Status >= http.StatusInternalServerError
	}
	var retrieveErr *oauth2.RetrieveError
	if ok := errors.As(err, &retrieveErr); ok {
		return retrieveErr.Response.StatusCode >= http.StatusInternalServerError
	}
	return false
}
