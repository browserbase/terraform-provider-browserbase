// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type multiMock struct {
	mu         sync.Mutex
	records    map[string]map[string]map[string]any
	next       int
	readStatus int
	rotations  int
	userAgents map[string]bool
}

var projects = map[string]string{"mock-a": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "mock-b": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"}

func (a *multiMock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.userAgents == nil {
		a.userAgents = map[string]bool{}
	}
	a.userAgents[r.UserAgent()] = true
	pid, ok := projects[r.Header.Get("X-BB-API-Key")]
	if !ok {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 2 && parts[0] == "projects" {
		if parts[1] != pid {
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": pid})
		return
	}
	if a.records == nil {
		a.records = map[string]map[string]map[string]any{}
	}
	if a.records[pid] == nil {
		a.records[pid] = map[string]map[string]any{}
	}
	if len(parts) == 3 {
		a.rotations++
		w.WriteHeader(500)
		return
	}
	if len(parts) < 1 || (parts[0] != "webhooks" && parts[0] != "navigation-policies") {
		w.WriteHeader(404)
		return
	}
	key := ""
	if len(parts) == 2 {
		key = parts[0] + "/" + parts[1]
	}
	if r.Method == "GET" && a.readStatus != 0 {
		w.WriteHeader(a.readStatus)
		return
	}
	if r.Method == "POST" {
		var m map[string]any
		if json.NewDecoder(r.Body).Decode(&m) != nil {
			w.WriteHeader(400)
			return
		}
		for _, existing := range a.records[pid] {
			if parts[0] == "webhooks" && existing["endpoint"] == m["endpoint"] {
				w.WriteHeader(409)
				return
			}
		}
		a.next++
		id := fmt.Sprintf("11111111-1111-4111-8111-%012d", a.next)
		m["id"] = id
		m["projectId"] = pid
		a.records[pid][parts[0]+"/"+id] = m
		out := map[string]any{}
		for k, v := range m {
			out[k] = v
		}
		if parts[0] == "webhooks" {
			out["secret"] = "whsec_mock_only"
		}
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	m, found := a.records[pid][key]
	if !found {
		w.WriteHeader(404)
		return
	}
	switch r.Method {
	case "GET":
		out := map[string]any{}
		for k, v := range m {
			out[k] = v
		}
		if xs, ok := out["eventTypes"].([]any); ok {
			copyXS := append([]any{}, xs...)
			for i, j := 0, len(copyXS)-1; i < j; i, j = i+1, j-1 {
				copyXS[i], copyXS[j] = copyXS[j], copyXS[i]
			}
			out["eventTypes"] = copyXS
		}
		_ = json.NewEncoder(w).Encode(out)
	case "PATCH":
		var patch map[string]any
		_ = json.NewDecoder(r.Body).Decode(&patch)
		for k, v := range patch {
			m[k] = v
		}
		_ = json.NewEncoder(w).Encode(m)
	case "DELETE":
		delete(a.records[pid], key)
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}
func multiFactories(t *testing.T, a *multiMock) map[string]func() (tfprotov6.ProviderServer, error) {
	s := httptest.NewServer(a)
	t.Cleanup(s.Close)
	return map[string]func() (tfprotov6.ProviderServer, error){"browserbase": providerserver.NewProtocol6WithError(&BrowserbaseProvider{version: "test", testBaseURL: s.URL})}
}
func multiConfig(extra string) string {
	return `provider "browserbase" {
 alias="a"
 api_key="mock-a"
}
provider "browserbase" {
 alias="b"
 api_key="mock-b"
}
resource "browserbase_navigation_policy" "a" {
 provider=browserbase.a
 name="Policy A"
}
resource "browserbase_navigation_policy" "b" {
 provider=browserbase.b
 name="Policy B"
}
resource "browserbase_webhook" "a" {
 provider=browserbase.a
 endpoint="https://example.com/` + extra + `a"
 event_types=["functions.builds.failed", "sessions.navigations.blocked"]
}
resource "browserbase_webhook" "b" {
 provider=browserbase.b
 endpoint="https://example.com/b"
 event_types=["functions.builds.failed"]
}`
}

// Reattach-based SDK acceptance tests share one server; aliases with different
// configurations require separate processes (covered by TestNativeProjectAliases).
func webhookConfig(extra string) string {
	s := multiConfig(extra)
	s = strings.Replace(s, `provider "browserbase" {
 alias="b"
 api_key="mock-b"
}
`, "", 1)
	return strings.ReplaceAll(s, "provider=browserbase.b", "provider=browserbase.a")
}
func TestAccWebhookLifecycle(t *testing.T) {
	t.Setenv("BROWSERBASE_API_KEY", "mock-a")
	a := &multiMock{}
	rn := "browserbase_webhook.a"
	base := webhookConfig("")
	updated := webhookConfig("updated-")
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: multiFactories(t, a), Steps: []resource.TestStep{
		{Config: base, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr("browserbase_navigation_policy.a", "project_id", projects["mock-a"]), resource.TestCheckResourceAttr("browserbase_navigation_policy.b", "project_id", projects["mock-a"]), resource.TestCheckResourceAttr(rn, "project_id", projects["mock-a"]), resource.TestCheckResourceAttr("browserbase_webhook.b", "project_id", projects["mock-a"]), resource.TestCheckResourceAttr(rn, "signing_secret", "whsec_mock_only"))},
		{Config: base, PlanOnly: true},
		{Config: updated, Check: resource.TestCheckResourceAttr(rn, "signing_secret", "whsec_mock_only")},
		{ResourceName: rn, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"signing_secret"}, ImportStateVerifyIdentifierAttribute: "id"},
		{Config: updated, PlanOnly: true},
		{Config: strings.Replace(updated, "mock-a", "mock-b", 1), PlanOnly: true, ExpectError: regexp.MustCompile("refusing to treat its")},
		{Config: updated, PlanOnly: true},
		{Config: updated, PlanOnly: true, ExpectNonEmptyPlan: true, PreConfig: func() {
			a.mu.Lock()
			for _, m := range a.records[projects["mock-a"]] {
				if m["endpoint"] != nil {
					m["endpoint"] = "https://example.com/external"
				}
			}
			a.mu.Unlock()
		}},
		{Config: updated},
		{Config: updated, PlanOnly: true, ExpectError: regexp.MustCompile("HTTP 403"), PreConfig: func() { a.mu.Lock(); a.readStatus = 403; a.mu.Unlock() }},
		{Config: updated, PlanOnly: true, PreConfig: func() { a.mu.Lock(); a.readStatus = 0; a.mu.Unlock() }},
		{Config: updated, PlanOnly: true, ExpectNonEmptyPlan: true, PreConfig: func() {
			a.mu.Lock()
			for k := range a.records[projects["mock-a"]] {
				if strings.HasPrefix(k, "webhooks/") {
					delete(a.records[projects["mock-a"]], k)
				}
			}
			a.mu.Unlock()
		}},
		{Config: updated},
	}, CheckDestroy: func(_ *terraform.State) error {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, m := range a.records {
			if len(m) > 0 {
				return fmt.Errorf("mock records not cleaned up")
			}
		}
		if a.rotations != 0 {
			return fmt.Errorf("unexpected secret rotation")
		}
		return nil
	}})
}
func TestWebhookValidation(t *testing.T) {
	for _, endpoint := range []string{"http://example.com", "https://", "https://user:password@example.com", "https://example.com/#fragment"} {
		m := WebhookModel{Endpoint: types.StringValue(endpoint), EventTypes: types.SetNull(types.StringType)}
		if !validateWebhook(m).HasError() {
			t.Fatal("invalid endpoint accepted")
		}
	}
}
