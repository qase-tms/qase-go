package clients

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fastRetryClient() *http.Client {
	t := newRetryTransport(nil)
	t.baseWait = time.Millisecond
	return &http.Client{Transport: t}
}

func TestRetryTransport_RetriesTransientStatusAndResendsBody(t *testing.T) {
	var calls int32
	var lastBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lastBody = string(body)
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := fastRetryClient().Post(srv.URL, "application/json", strings.NewReader(`{"results":[]}`))
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if calls != 3 {
		t.Errorf("server got %d requests, want 3", calls)
	}
	if lastBody != `{"results":[]}` {
		t.Errorf("retried request body = %q, want the original body", lastBody)
	}
}

func TestRetryTransport_DoesNotRetryClientErrors(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	resp, err := fastRetryClient().Get(srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	resp.Body.Close()

	if calls != 1 {
		t.Errorf("server got %d requests, want 1", calls)
	}
}

func TestRetryTransport_GivesUpAfterMaxRetries(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	resp, err := fastRetryClient().Get(srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429 after giving up", resp.StatusCode)
	}
	if want := int32(httpMaxRetries + 1); calls != want {
		t.Errorf("server got %d requests, want %d", calls, want)
	}
}

func TestRetryTransport_StopsWhenContextIsCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	transport := newRetryTransport(nil)
	transport.baseWait = time.Hour
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)

	start := time.Now()
	_, err := (&http.Client{Transport: transport}).Do(req)
	if err == nil {
		t.Fatal("expected an error after the context was cancelled")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("retry wait ignored the context: took %s", elapsed)
	}
}

func TestNewClients_UseRetryingTransportWithTimeout(t *testing.T) {
	v1, _ := NewV1Client(ClientConfig{APIToken: "token"})
	if _, ok := v1.client.GetConfig().HTTPClient.Transport.(*retryTransport); !ok {
		t.Error("v1 client does not retry")
	}
	if v1.client.GetConfig().HTTPClient == http.DefaultClient {
		t.Error("v1 client must not modify the shared http.DefaultClient")
	}

	v2, _ := NewV2Client(ClientConfig{APIToken: "token"})
	httpClient := v2.client.GetConfig().HTTPClient
	if _, ok := httpClient.Transport.(*retryTransport); !ok {
		t.Error("v2 client does not retry")
	}
	if httpClient.Timeout != httpTimeout {
		t.Errorf("v2 timeout = %s, want %s", httpClient.Timeout, httpTimeout)
	}
	if httpClient == http.DefaultClient || http.DefaultClient.Transport != nil || http.DefaultClient.Timeout != 0 {
		t.Error("v2 client must not modify the shared http.DefaultClient")
	}
}
