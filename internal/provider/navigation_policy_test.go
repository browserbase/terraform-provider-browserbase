// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/browserbase/terraform-provider-browserbase-policies-webhooks/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestValidation(t *testing.T) {
	base := PolicyModel{Name: types.StringValue("test"), Description: types.StringValue(""), AllowedCategories: types.SetNull(types.StringType), BlockedCategories: types.SetNull(types.StringType), DomainOverrides: types.MapNull(types.StringType)}
	if validateModel(base).HasError() {
		t.Fatal("valid model rejected")
	}
	cases := []struct {
		name   string
		change func(*PolicyModel)
	}{
		{"empty name", func(m *PolicyModel) { m.Name = types.StringValue("") }},
		{"long name", func(m *PolicyModel) { m.Name = types.StringValue(strings.Repeat("x", 129)) }},
		{"bad decision", func(m *PolicyModel) { m.DefaultDecision = types.StringValue("permit") }},
		{"bad category", func(m *PolicyModel) {
			m.AllowedCategories = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("not-a-category")})
		}},
	}
	for _, domain := range []string{"Example.com", "example.com.", "https://example.com", "*.example.com", "example.com/a", "example.com:443", "a..com", "-a.com"} {
		d := domain
		cases = append(cases, struct {
			name   string
			change func(*PolicyModel)
		}{d, func(m *PolicyModel) {
			m.DomainOverrides = types.MapValueMust(types.StringType, map[string]attr.Value{d: types.StringValue("allow")})
		}})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := base
			tc.change(&m)
			if !validateModel(m).HasError() {
				t.Fatal("invalid model accepted")
			}
		})
	}
}
func TestRoundTripStableCollections(t *testing.T) {
	p := client.Policy{ID: "11111111-1111-4111-8111-111111111111", ProjectID: "22222222-2222-4222-8222-222222222222", PolicyFields: client.PolicyFields{Name: "test", Enabled: true, DefaultDecision: "block", UnknownDomainBehavior: "block", AllowedCategories: []string{"travel", "business"}, DomainOverrides: []client.Override{{Domain: "z.example.com", Decision: "allow"}, {Domain: "a.example.com", Decision: "block"}}}}
	m, d := fromAPI(context.Background(), p)
	if d.HasError() {
		t.Fatal(d)
	}
	f, d := m.fields(context.Background())
	if d.HasError() {
		t.Fatal(d)
	}
	if f.AllowedCategories[0] != "business" || f.DomainOverrides[0].Domain != "a.example.com" || f.BlockedCategories == nil {
		t.Fatal("unstable or null collection")
	}
}

type mockAPI struct {
	mu               sync.Mutex
	p                *client.Policy
	readStatus       int
	projectStatus    int
	protectDefault   bool
	created, deleted int
	methods          []string
}

func (a *mockAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.methods = append(a.methods, r.Method)
	if r.Header.Get("X-BB-API-Key") != "mock-only" {
		w.WriteHeader(401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/projects/22222222-2222-4222-8222-222222222222" {
		if a.projectStatus != 0 {
			w.WriteHeader(a.projectStatus)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "22222222-2222-4222-8222-222222222222"})
		return
	}
	if r.Method == "GET" && a.readStatus != 0 {
		w.WriteHeader(a.readStatus)
		return
	}
	if r.URL.Path != "/navigation-policies" && r.URL.Path != "/navigation-policies/11111111-1111-4111-8111-111111111111" {
		w.WriteHeader(404)
		return
	}
	switch r.Method {
	case "POST":
		var f client.PolicyFields
		if json.NewDecoder(r.Body).Decode(&f) != nil {
			w.WriteHeader(400)
			return
		}
		a.created++
		a.p = &client.Policy{ID: "11111111-1111-4111-8111-111111111111", ProjectID: "22222222-2222-4222-8222-222222222222", PolicyFields: f}
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(a.p)
	case "GET":
		if a.p == nil {
			w.WriteHeader(404)
			return
		}
		p := *a.p
		// Return sets/overrides in an order unlike the submitted configuration.
		p.AllowedCategories = append([]string{}, p.AllowedCategories...)
		p.BlockedCategories = append([]string{}, p.BlockedCategories...)
		p.DomainOverrides = append([]client.Override{}, p.DomainOverrides...)
		for i, j := 0, len(p.AllowedCategories)-1; i < j; i, j = i+1, j-1 {
			p.AllowedCategories[i], p.AllowedCategories[j] = p.AllowedCategories[j], p.AllowedCategories[i]
		}
		for i, j := 0, len(p.DomainOverrides)-1; i < j; i, j = i+1, j-1 {
			p.DomainOverrides[i], p.DomainOverrides[j] = p.DomainOverrides[j], p.DomainOverrides[i]
		}
		_ = json.NewEncoder(w).Encode(p)
	case "PATCH":
		if a.p == nil {
			w.WriteHeader(404)
			return
		}
		var f client.PolicyFields
		_ = json.NewDecoder(r.Body).Decode(&f)
		if !f.Enabled && a.protectDefault {
			w.WriteHeader(409)
			return
		}
		a.p.PolicyFields = f
		_ = json.NewEncoder(w).Encode(a.p)
	case "DELETE":
		a.p = nil
		a.deleted++
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}

func testFactories(t *testing.T, a *mockAPI) map[string]func() (tfprotov6.ProviderServer, error) {
	s := httptest.NewServer(a)
	t.Cleanup(s.Close)
	c, err := client.New(s.URL, "mock-only", time.Second, "test")
	if err != nil {
		t.Fatal(err)
	}
	return map[string]func() (tfprotov6.ProviderServer, error){"browserbase": providerserver.NewProtocol6WithError(&BrowserbaseProvider{version: "test", testClient: c})}
}

const minimal = `resource "browserbase_navigation_policy" "test" { name = "Terraform test" }`
const full = `resource "browserbase_navigation_policy" "test" {
 name = "Terraform updated"
 description = "Test policy"
 allowed_categories = ["travel", "business"]
 blocked_categories = ["gambling"]
 domain_overrides = { "z.example.com" = "allow", "a.example.com" = "block" }
}`
const cleared = `resource "browserbase_navigation_policy" "test" {
 name = "Terraform updated"
 description = ""
 allowed_categories = []
 blocked_categories = []
 domain_overrides = {}
}`

// Terraform CLI acceptance against an isolated in-memory HTTP API, never BB.
func TestAccNavigationPolicyLifecycle(t *testing.T) {
	a := &mockAPI{}
	factories := testFactories(t, a)
	rn := "browserbase_navigation_policy.test"
	steps := []resource.TestStep{
		{Config: minimal, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(rn, "enabled", "true"), resource.TestCheckResourceAttr(rn, "default_decision", "block"), resource.TestCheckResourceAttr(rn, "unknown_domain_behavior", "block"), resource.TestCheckResourceAttr(rn, "allowed_categories.#", "0"), resource.TestCheckResourceAttr(rn, "domain_overrides.%", "0"))},
		{Config: minimal, PlanOnly: true},
		{Config: full, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(rn, "allowed_categories.#", "2"), resource.TestCheckResourceAttr(rn, "domain_overrides.%", "2"))},
		{ResourceName: rn, ImportState: true, ImportStateVerify: true},
		{Config: full, PlanOnly: true},
		{Config: full, PlanOnly: true, ExpectNonEmptyPlan: true, PreConfig: func() { a.mu.Lock(); a.p.Name = "External edit"; a.mu.Unlock() }},
		{Config: full, Check: resource.TestCheckResourceAttr(rn, "name", "Terraform updated")},
		{Config: strings.Replace(full, `description = "Test policy"`, `enabled = false`, 1), ExpectError: regexp.MustCompile("project's default policy"), PreConfig: func() { a.mu.Lock(); a.protectDefault = true; a.mu.Unlock() }},
		{Config: full, PlanOnly: true, PreConfig: func() { a.mu.Lock(); a.protectDefault = false; a.mu.Unlock() }},
		{Config: strings.Replace(full, `description = "Test policy"`, "enabled = false\n default_decision = \"allow\"\n unknown_domain_behavior = \"allow\"", 1), Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(rn, "enabled", "false"), resource.TestCheckResourceAttr(rn, "default_decision", "allow"), resource.TestCheckResourceAttr(rn, "unknown_domain_behavior", "allow"))},
		{Config: full, Check: resource.TestCheckResourceAttr(rn, "enabled", "true")},
		{Config: cleared, Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(rn, "allowed_categories.#", "0"), resource.TestCheckResourceAttr(rn, "blocked_categories.#", "0"), resource.TestCheckResourceAttr(rn, "domain_overrides.%", "0"), resource.TestCheckResourceAttr(rn, "description", ""))},
	}
	for _, status := range []int{401, 403, 429, 500} {
		st := status
		steps = append(steps,
			resource.TestStep{Config: cleared, PlanOnly: true, ExpectError: regexp.MustCompile(fmt.Sprintf("HTTP %d", st)), PreConfig: func() { a.mu.Lock(); a.readStatus = st; a.mu.Unlock() }},
			resource.TestStep{Config: cleared, PlanOnly: true, PreConfig: func() { a.mu.Lock(); a.readStatus = 0; a.mu.Unlock() }},
		)
	}
	steps = append(steps, resource.TestStep{Config: cleared, PlanOnly: true, ExpectNonEmptyPlan: true, PreConfig: func() { a.mu.Lock(); a.p = nil; a.mu.Unlock() }}, resource.TestStep{Config: cleared})
	steps = append(steps,
		resource.TestStep{Config: cleared, PlanOnly: true, ExpectError: regexp.MustCompile(`refusing to treat its\s+resource as deleted`), PreConfig: func() { a.mu.Lock(); a.projectStatus = 404; a.mu.Unlock() }},
		resource.TestStep{Config: cleared, PlanOnly: true, PreConfig: func() { a.mu.Lock(); a.projectStatus = 0; a.mu.Unlock() }},
	)
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps, CheckDestroy: func(_ *terraform.State) error {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.p != nil {
			return fmt.Errorf("mock policy not deleted")
		}
		return nil
	}})
}

func TestProviderMissingCredential(t *testing.T) {
	t.Setenv("BROWSERBASE_API_KEY", "")
	p := New("test")()
	var schemaResponse provider.SchemaResponse
	p.Schema(context.Background(), provider.SchemaRequest{}, &schemaResponse)
	config := tfsdk.Config{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"api_key": tftypes.String}}, map[string]tftypes.Value{"api_key": tftypes.NewValue(tftypes.String, nil)})}
	var resp provider.ConfigureResponse
	p.Configure(context.Background(), provider.ConfigureRequest{Config: config}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("missing credential accepted")
	}
}
