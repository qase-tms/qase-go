package clients

import (
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/qase-tms/qase-go/pkg/qase-go/logging"
)

const (
	// Generous because one request can carry a 128 MB attachment batch.
	httpTimeout       = 5 * time.Minute
	httpMaxRetries    = 3
	httpRetryBaseWait = time.Second
	httpRetryMaxWait  = 30 * time.Second
)

// retryTransport retries requests that failed on the network or were
// rejected with a status that means "try again later".
type retryTransport struct {
	base       http.RoundTripper
	maxRetries int
	baseWait   time.Duration
}

func newRetryTransport(base http.RoundTripper) *retryTransport {
	if base == nil {
		base = http.DefaultTransport
	}
	return &retryTransport{base: base, maxRetries: httpMaxRetries, baseWait: httpRetryBaseWait}
}

// newHTTPClient returns a client with retries and a timeout, keeping any
// transport set process-wide on http.DefaultClient.
func newHTTPClient() *http.Client {
	return &http.Client{
		Transport: newRetryTransport(http.DefaultClient.Transport),
		Timeout:   httpTimeout,
	}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := t.base.RoundTrip(req)
		if attempt >= t.maxRetries || !shouldRetry(resp, err) {
			return resp, err
		}
		// A consumed body cannot be sent again.
		if req.Body != nil && req.GetBody == nil {
			return resp, err
		}

		wait := t.backoff(attempt, resp)
		if resp != nil {
			resp.Body.Close()
			logging.Debug("Qase API returned %s, retrying in %s (attempt %d of %d)", resp.Status, wait, attempt+1, t.maxRetries)
		} else {
			logging.Debug("Qase API request failed: %v, retrying in %s (attempt %d of %d)", err, wait, attempt+1, t.maxRetries)
		}

		timer := time.NewTimer(wait)
		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}

		if req.GetBody != nil {
			body, bodyErr := req.GetBody()
			if bodyErr != nil {
				return nil, bodyErr
			}
			req = req.Clone(req.Context())
			req.Body = body
		}
	}
}

func shouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func (t *retryTransport) backoff(attempt int, resp *http.Response) time.Duration {
	if resp != nil {
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds >= 0 {
			wait := time.Duration(seconds) * time.Second
			if wait > httpRetryMaxWait {
				wait = httpRetryMaxWait
			}
			return wait
		}
	}
	wait := t.baseWait << attempt
	if wait > httpRetryMaxWait {
		wait = httpRetryMaxWait
	}
	// Jitter keeps parallel package processes from retrying in lockstep.
	return wait/2 + time.Duration(rand.Int63n(int64(wait/2)+1))
}
