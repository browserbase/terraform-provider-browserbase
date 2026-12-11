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

func TestWebhookFailuresNoRetryOrDisclosure(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 409, 422, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "POST" || r.URL.Path != "/webhooks" || r.Header.Get("X-BB-API-Key") != "mock-key" {
					t.Error("incorrect webhook request")
				}
				w.WriteHeader(status)
				w.Write([]byte(`{"secret":"reflected-secret"}`))
			}))
			defer s.Close()
			c, _ := New(s.URL, "mock-key", time.Second, "test")
			_, err := c.CreateWebhook(context.Background(), WebhookFields{Endpoint: "https://example.com", EventTypes: []string{"sessions.navigations.blocked"}})
			var he *HTTPError
			if !errors.As(err, &he) || he.Status != status || calls.Load() != 1 {
				t.Fatalf("unexpected error/retry: %v", err)
			}
			if strings.Contains(err.Error(), "reflected-secret") || strings.Contains(err.Error(), "mock-key") {
				t.Fatal("sensitive data disclosed")
			}
			if status == 409 && (!strings.Contains(err.Error(), "webhook endpoint") || strings.Contains(err.Error(), "default policy")) {
				t.Fatal("wrong conflict diagnostic")
			}
		})
	}
}
func TestDeleteMissingWebhookIsIdempotent(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	c, _ := New(s.URL, "mock-key", time.Second, "test")
	if err := c.DeleteWebhook(context.Background(), "id"); err != nil {
		t.Fatal(err)
	}
}
