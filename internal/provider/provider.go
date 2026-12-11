// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"
	"os"
	"time"

	"github.com/browserbase/terraform-provider-browserbase-policies-webhooks/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type BrowserbaseProvider struct {
	version     string
	testClient  *client.Client
	testBaseURL string
}

type ProviderModel struct {
	APIKey types.String `tfsdk:"api_key"`
}

var _ provider.Provider = &BrowserbaseProvider{}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &BrowserbaseProvider{version: version} }
}

func (p *BrowserbaseProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	// Keep the short HCL resource prefix; the Registry source is separately scoped.
	resp.TypeName = "browserbase"
	resp.Version = p.version
}
func (p *BrowserbaseProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Browserbase policy and webhook configuration. Each provider instance is scoped by its project key.", Attributes: map[string]schema.Attribute{
		"api_key": schema.StringAttribute{Optional: true, Sensitive: true, Description: "Project API key. Defaults to BROWSERBASE_API_KEY. For aliases, use an ephemeral sensitive variable rather than a literal or ordinary persistent variable."},
	}}
}
func (p *BrowserbaseProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	c := p.testClient
	if c == nil {
		var data ProviderModel
		resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if data.APIKey.IsUnknown() {
			resp.Diagnostics.AddError("Unknown API key", "Provider credentials must be known before planning.")
			return
		}
		key := os.Getenv("BROWSERBASE_API_KEY")
		if !data.APIKey.IsNull() {
			key = data.APIKey.ValueString()
		}
		base := client.DefaultBaseURL
		if p.testBaseURL != "" {
			base = p.testBaseURL
		}
		var err error
		c, err = client.New(base, key, 20*time.Second, p.version)
		if err != nil {
			resp.Diagnostics.AddError("Browserbase authentication configuration", err.Error())
			return
		}
	}
	resp.ResourceData = c
}
func (p *BrowserbaseProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewNavigationPolicyResource, NewWebhookResource}
}
func (p *BrowserbaseProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
