// SPDX-License-Identifier: MPL-2.0
package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHTTPFailuresAndNoCreateRetry(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 409, 422, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"message":"REFLECTED_SECRET"}`))
			}))
			defer s.Close()
			c, err := New(s.URL, "TEST_CREDENTIAL", time.Second, "test")
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Create(context.Background(), PolicyFields{})
			var he *HTTPError
			if !errors.As(err, &he) || he.Status != status {
				t.Fatalf("wrong error: %v", err)
			}
			if calls.Load() != 1 {
				t.Fatalf("POST retried %d times", calls.Load())
			}
			if strings.Contains(err.Error(), "REFLECTED_SECRET") || strings.Contains(err.Error(), "TEST_CREDENTIAL") {
				t.Fatal("secret leaked in diagnostic")
			}
		})
	}
}
func TestTimeoutAndCancellation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(80 * time.Millisecond); w.WriteHeader(200) }))
	defer s.Close()
	c, _ := New(s.URL, "test", 10*time.Millisecond, "test")
	_, err := c.Read(context.Background(), "policy")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected safe timeout, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.Read(ctx, "policy")
	if err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
func TestRedirectDoesNotForwardCredential(t *testing.T) {
	var calls atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer target.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target.URL)
		w.WriteHeader(302)
	}))
	defer s.Close()
	c, _ := New(s.URL, "test", time.Second, "test")
	_, err := c.Read(context.Background(), "id")
	if err == nil || calls.Load() != 0 {
		t.Fatal("redirect unexpectedly followed")
	}
}
func TestDeleteMissingIsIdempotent(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	c, _ := New(s.URL, "test", time.Second, "test")
	if err := c.Delete(context.Background(), "id"); err != nil {
		t.Fatal(err)
	}
}

func TestUserAgentUsesBuildVersion(t *testing.T) {
	for _, test := range []struct{ version, want string }{
		{"0.2.0-beta.1", "terraform-provider-browserbase-policies-webhooks/0.2.0-beta.1"},
		{"1.2.3", "terraform-provider-browserbase-policies-webhooks/1.2.3"},
		{"", "terraform-provider-browserbase-policies-webhooks/dev"},
	} {
		t.Run(test.want, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.UserAgent() != test.want {
					t.Errorf("User-Agent = %q, want %q", r.UserAgent(), test.want)
				}
				_, _ = w.Write([]byte(`{"id":"policy"}`))
			}))
			defer s.Close()
			c, err := New(s.URL, "mock-key", time.Second, test.version)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.Read(context.Background(), "policy"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
