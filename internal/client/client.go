// SPDX-License-Identifier: MPL-2.0
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.browserbase.com/v1"

type Override struct {
	Domain   string `json:"domain"`
	Decision string `json:"decision"`
}

type PolicyFields struct {
	Name                  string     `json:"name"`
	Description           string     `json:"description"`
	Enabled               bool       `json:"enabled"`
	DefaultDecision       string     `json:"defaultDecision"`
	UnknownDomainBehavior string     `json:"unknownDomainBehavior"`
	AllowedCategories     []string   `json:"allowedCategories"`
	BlockedCategories     []string   `json:"blockedCategories"`
	DomainOverrides       []Override `json:"domainOverrides"`
}

type Policy struct {
	PolicyFields
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
}

// HTTPError intentionally excludes server bodies and request headers. They can
// contain reflected credentials or other sensitive data.
type HTTPError struct {
	Status   int
	Resource string
}

func (e *HTTPError) Error() string {
	hint := "Request failed; inspect the configuration and retry deliberately."
	switch e.Status {
	case 400, 422:
		hint = "The API rejected the resource configuration."
	case 401:
		hint = "Authentication failed; check BROWSERBASE_API_KEY."
	case 403:
		hint = "The project key is not authorized for this operation."
	case 404:
		hint = "The requested resource was not found in the authenticated project."
	case 409:
		if strings.HasPrefix(e.Resource, "/webhooks") {
			hint = "Conflict: the webhook endpoint may already be registered in this project. Import the existing webhook instead of recreating it."
		} else {
			hint = "Conflict: a project's default policy cannot be deleted or disabled; change or clear that assignment in project settings first."
		}
	case 429:
		hint = "Rate limit reached; retry later. No automatic retry was made."
	}
	return fmt.Sprintf("Browserbase API returned HTTP %d. %s", e.Status, hint)
}

func IsNotFound(err error) bool { var e *HTTPError; return errors.As(err, &e) && e.Status == 404 }

type Client struct {
	baseURL, apiKey, version string
	http                     *http.Client
}

func New(baseURL, apiKey string, timeout time.Duration, version string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid API base URL")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("BROWSERBASE_API_KEY must be set")
	}
	version = strings.TrimSpace(version)
	if version == "" {
		version = "dev"
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, version: version, http: &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (c *Client) request(ctx context.Context, method, resource string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return errors.New("could not encode Browserbase request")
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+resource, body)
	if err != nil {
		return errors.New("could not prepare Browserbase API request")
	}
	req.Header.Set("X-BB-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-browserbase-policies-webhooks/"+c.version)
	// Deliberately no request retries: a timed-out POST may have created a policy.
	res, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return errors.New("Browserbase request canceled or deadline exceeded; remote changes may have succeeded")
		}
		var timeout interface{ Timeout() bool }
		if errors.As(err, &timeout) && timeout.Timeout() {
			return errors.New("Browserbase request timed out; remote changes may have succeeded; no automatic retry was made")
		}
		return errors.New("Browserbase transport failed; remote changes may have succeeded; no automatic retry was made")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return &HTTPError{Status: res.StatusCode, Resource: resource}
	}
	if out != nil {
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out); err != nil {
			return errors.New("could not decode Browserbase response; remote changes may have succeeded")
		}
	}
	return nil
}

func (c *Client) Create(ctx context.Context, in PolicyFields) (Policy, error) {
	var out Policy
	err := c.request(ctx, http.MethodPost, "/navigation-policies", in, &out)
	return out, err
}
func (c *Client) Read(ctx context.Context, id string) (Policy, error) {
	var out Policy
	err := c.request(ctx, http.MethodGet, "/navigation-policies/"+url.PathEscape(id), nil, &out)
	return out, err
}
func (c *Client) Update(ctx context.Context, id string, in PolicyFields) (Policy, error) {
	var out Policy
	err := c.request(ctx, http.MethodPatch, "/navigation-policies/"+url.PathEscape(id), in, &out)
	return out, err
}
func (c *Client) Delete(ctx context.Context, id string) error {
	err := c.request(ctx, http.MethodDelete, "/navigation-policies/"+url.PathEscape(id), nil, nil)
	if IsNotFound(err) {
		return nil
	}
	return err
}

// VerifyProject prevents a different project's valid key turning a policy 404
// into an apparent deletion and accidental recreation in the wrong project.
func (c *Client) VerifyProject(ctx context.Context, id string) error {
	var project struct {
		ID string `json:"id"`
	}
	if err := c.request(ctx, http.MethodGet, "/projects/"+url.PathEscape(id), nil, &project); err != nil {
		return fmt.Errorf("cannot verify access to the project's existing state; refusing to treat its resource as deleted: %w", err)
	}
	if project.ID != id {
		return errors.New("API key project does not match resource state")
	}
	return nil
}
