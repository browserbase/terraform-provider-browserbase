// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	framework "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// TestMain becomes an isolated provider only in explicitly marked subprocesses.
// The endpoint override exists solely in this test binary, never the release.
func TestMain(m *testing.M) {
	if os.Getenv("BB_TEST_PROVIDER_PROCESS") != "1" {
		os.Exit(m.Run())
	}
	endpoint := os.Getenv("BB_TEST_ENDPOINT")
	if !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
		os.Exit(2)
	}
	err := providerserver.Serve(context.Background(), func() framework.Provider {
		return &BrowserbaseProvider{version: "0.2.0", testBaseURL: endpoint}
	}, providerserver.ServeOpts{Address: "browserbase.local/local/browserbase-policies-webhooks"})
	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

// Normal Terraform process isolation is essential here. Reattach-based tests
// deliberately reuse one server and cannot isolate differently configured aliases.
func TestNativeProjectAliases(t *testing.T) {
	if os.Getenv("TF_ACC") != "1" {
		t.Skip("set TF_ACC=1 for Terraform CLI integration")
	}
	tf := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if tf == "" {
		tf = "terraform"
	}
	a := &multiMock{}
	s := httptest.NewServer(a)
	defer s.Close()
	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	platform := runtime.GOOS + "_" + runtime.GOARCH
	pluginDir := filepath.Join(dir, "mirror", "browserbase.local", "local", "browserbase-policies-webhooks", "0.2.0", platform)
	if err = os.MkdirAll(pluginDir, 0700); err != nil {
		t.Fatal(err)
	}
	// Copy the native test executable so Terraform can spawn it normally on all OSes.
	pluginName := "terraform-provider-browserbase-policies-webhooks_v0.2.0"
	if runtime.GOOS == "windows" {
		pluginName += ".exe"
	}
	content, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(pluginDir, pluginName), content, 0700); err != nil {
		t.Fatal(err)
	}
	mirror, _ := json.Marshal(filepath.Join(dir, "mirror"))
	rc := filepath.Join(dir, "terraform.rc")
	if err = os.WriteFile(rc, []byte("provider_installation {\n filesystem_mirror {\n path = "+string(mirror)+"\n include = [\"browserbase.local/local/browserbase-policies-webhooks\"]\n }\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	header := `terraform {
 required_providers {
  browserbase = {source="browserbase.local/local/browserbase-policies-webhooks", version="0.2.0"}
 }
}
`
	if err = os.WriteFile(filepath.Join(dir, "main.tf"), []byte(header+multiConfig("")), 0600); err != nil {
		t.Fatal(err)
	}
	env := []string{}
	for _, v := range os.Environ() {
		if strings.HasPrefix(v, "TF_") || strings.HasPrefix(v, "BROWSERBASE_API_KEY=") {
			continue
		}
		env = append(env, v)
	}
	env = append(env, "BROWSERBASE_API_KEY=mock-a", "TF_CLI_CONFIG_FILE="+rc, "TF_IN_AUTOMATION=1", "CHECKPOINT_DISABLE=1", "BB_TEST_PROVIDER_PROCESS=1", "BB_TEST_ENDPOINT="+s.URL)
	run := func(want int, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(tf, args...)
		cmd.Dir = dir
		cmd.Env = env
		out, e := cmd.CombinedOutput()
		code := 0
		if e != nil {
			if exit, ok := e.(*exec.ExitError); ok {
				code = exit.ExitCode()
			} else {
				t.Fatal(e)
			}
		}
		if code != want {
			t.Fatalf("terraform %v exit %d expected %d: %s", args, code, want, out)
		}
		return out
	}
	run(0, "init", "-no-color", "-input=false")
	defer func() {
		os.WriteFile(filepath.Join(dir, "main.tf"), []byte(header+multiConfig("")), 0600)
		run(0, "destroy", "-auto-approve", "-no-color", "-input=false")
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, records := range a.records {
			if len(records) > 0 {
				t.Error("alias resources remain after destroy")
			}
		}
	}()
	run(0, "apply", "-auto-approve", "-no-color", "-input=false")
	a.mu.Lock()
	correctBuildVersion := len(a.userAgents) == 1 && a.userAgents["terraform-provider-browserbase-policies-webhooks/0.2.0"]
	a.mu.Unlock()
	if !correctBuildVersion {
		t.Fatal("provider build version did not reach the API client's User-Agent")
	}
	run(0, "plan", "-detailed-exitcode", "-no-color", "-input=false")
	var state struct {
		Values struct {
			RootModule struct {
				Resources []struct {
					Address string
					Values  map[string]any
				}
			} `json:"root_module"`
		}
	}
	if err = json.Unmarshal(run(0, "show", "-json"), &state); err != nil {
		t.Fatal(err)
	}
	if len(state.Values.RootModule.Resources) != 4 {
		t.Fatal("expected four resources")
	}
	for _, r := range state.Values.RootModule.Resources {
		key := "mock-a"
		if strings.HasSuffix(r.Address, ".b") {
			key = "mock-b"
		}
		if r.Values["project_id"] != projects[key] {
			t.Errorf("%s: wrong project", r.Address)
		}
	}
	// Import through the second alias must use its key, not the default environment.
	for _, r := range state.Values.RootModule.Resources {
		if strings.HasSuffix(r.Address, ".b") {
			run(0, "state", "rm", r.Address)
			run(0, "import", "-no-color", "-input=false", r.Address, r.Values["id"].(string))
		}
	}
	run(0, "plan", "-detailed-exitcode", "-no-color", "-input=false")
	// Ephemeral provider inputs must not be retained in saved plans or state.
	ephemeral := header + `variable "project_a_key" {
 type=string
 sensitive=true
 ephemeral=true
}
variable "project_b_key" {
 type=string
 sensitive=true
 ephemeral=true
}
` + strings.ReplaceAll(strings.ReplaceAll(multiConfig(""), `api_key="mock-a"`, "api_key=var.project_a_key"), `api_key="mock-b"`, "api_key=var.project_b_key")
	os.WriteFile(filepath.Join(dir, "main.tf"), []byte(ephemeral), 0600)
	env = append(env, "TF_VAR_project_a_key=mock-a", "TF_VAR_project_b_key=mock-b")
	run(0, "plan", "-out=ephemeral.tfplan", "-detailed-exitcode", "-no-color", "-input=false")
	for _, args := range [][]string{{"show", "-json", "ephemeral.tfplan"}, {"show", "-json"}} {
		raw := run(0, args...)
		if strings.Contains(string(raw), "mock-a") || strings.Contains(string(raw), "mock-b") {
			t.Fatal("provider credentials retained in plan/state JSON")
		}
	}
	// A key switch must fail instead of interpreting the other project's 404 as deletion.
	bad := strings.Replace(multiConfig(""), `api_key="mock-a"`, `api_key="mock-b"`, 1)
	os.WriteFile(filepath.Join(dir, "main.tf"), []byte(header+bad), 0600)
	out := run(1, "plan", "-no-color", "-input=false")
	if !strings.Contains(string(out), "refusing to treat its") {
		t.Fatal("missing wrong-project diagnostic")
	}
	os.WriteFile(filepath.Join(dir, "main.tf"), []byte(header+multiConfig("")), 0600)
	run(0, "plan", "-detailed-exitcode", "-no-color", "-input=false")
}
