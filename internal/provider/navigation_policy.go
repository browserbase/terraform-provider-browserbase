// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"
	"regexp"
	"sort"
	"unicode/utf8"

	"github.com/browserbase/terraform-provider-browserbase-policies-webhooks/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type NavigationPolicyResource struct{ client *client.Client }
type PolicyModel struct {
	ID                    types.String `tfsdk:"id"`
	ProjectID             types.String `tfsdk:"project_id"`
	Name                  types.String `tfsdk:"name"`
	Description           types.String `tfsdk:"description"`
	Enabled               types.Bool   `tfsdk:"enabled"`
	DefaultDecision       types.String `tfsdk:"default_decision"`
	UnknownDomainBehavior types.String `tfsdk:"unknown_domain_behavior"`
	AllowedCategories     types.Set    `tfsdk:"allowed_categories"`
	BlockedCategories     types.Set    `tfsdk:"blocked_categories"`
	DomainOverrides       types.Map    `tfsdk:"domain_overrides"`
}

var _ resource.Resource = &NavigationPolicyResource{}
var _ resource.ResourceWithImportState = &NavigationPolicyResource{}
var _ resource.ResourceWithValidateConfig = &NavigationPolicyResource{}

func NewNavigationPolicyResource() resource.Resource { return &NavigationPolicyResource{} }

func (r *NavigationPolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_navigation_policy"
}
func (r *NavigationPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manages a navigation policy in the authenticated project. It does not assign the project default. Changes apply to new sessions, not running sessions.", Attributes: map[string]schema.Attribute{
		"id":                      schema.StringAttribute{Computed: true, Description: "Policy ID. Used for import and session browserSettings.riskPolicyId.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"project_id":              schema.StringAttribute{Computed: true, Description: "Owning project, determined by the API key.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                    schema.StringAttribute{Required: true, Description: "Display name, 1–128 characters; not a unique identifier."},
		"description":             schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), Description: "Notes, up to 1024 characters. Defaults to empty."},
		"enabled":                 schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Whether new sessions may use the policy. Defaults to true."},
		"default_decision":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("block"), Description: "allow or block. Defaults to block."},
		"unknown_domain_behavior": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("block"), Description: "allow or block for unclassified domains. Defaults to block."},
		"allowed_categories":      schema.SetAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})), Description: "Allowed category slugs. Defaults to an empty set; [] clears it."},
		"blocked_categories":      schema.SetAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})), Description: "Blocked category slugs. Defaults to an empty set; [] clears it."},
		"domain_overrides":        schema.MapAttribute{ElementType: types.StringType, Optional: true, Computed: true, Default: mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})), Description: "At most 500 canonical lowercase hostnames mapped to allow/block. No URL schemes, paths, wildcards or trailing dots. Defaults to {}; {} clears it."},
	}}
}
func (r *NavigationPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Provider client configuration", "Unexpected Browserbase client type.")
		return
	}
	r.client = c
}

var hostname = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)
var policyUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var categorySet = func() map[string]bool {
	m := map[string]bool{}
	for _, s := range []string{"adult", "ai-tools", "alcohol-tobacco", "business", "child-abuse", "communication", "dating", "drugs", "education", "entertainment", "finance", "gambling", "games", "government-military", "hacking", "hate", "health", "illegal-activity", "infrastructure", "kids", "lifestyle", "malware", "newly-registered", "news", "parked-inactive", "phishing-scams", "piracy", "proxy-anonymizer", "search-portal", "self-harm", "shopping", "social-media", "society-culture", "sports", "technology", "terrorism-extremism", "travel", "url-shortener", "violence", "weapons"} {
		m[s] = true
	}
	return m
}()

func validateModel(m PolicyModel) diag.Diagnostics {
	var d diag.Diagnostics
	if !m.Name.IsNull() && !m.Name.IsUnknown() && (utf8.RuneCountInString(m.Name.ValueString()) < 1 || utf8.RuneCountInString(m.Name.ValueString()) > 128) {
		d.AddAttributeError(path.Root("name"), "Invalid policy name", "Use 1–128 characters.")
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() && utf8.RuneCountInString(m.Description.ValueString()) > 1024 {
		d.AddAttributeError(path.Root("description"), "Invalid description", "Use at most 1024 characters.")
	}
	for k, v := range map[string]types.String{"default_decision": m.DefaultDecision, "unknown_domain_behavior": m.UnknownDomainBehavior} {
		if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "allow" && v.ValueString() != "block" {
			d.AddAttributeError(path.Root(k), "Invalid decision", "Use allow or block.")
		}
	}
	for k, v := range map[string]types.Set{"allowed_categories": m.AllowedCategories, "blocked_categories": m.BlockedCategories} {
		if v.IsNull() || v.IsUnknown() {
			continue
		}
		for _, x := range v.Elements() {
			s := x.(types.String)
			if s.IsNull() {
				d.AddAttributeError(path.Root(k), "Invalid category", "Category values cannot be null.")
			} else if !s.IsUnknown() && !categorySet[s.ValueString()] {
				d.AddAttributeError(path.Root(k), "Invalid category", "Use a published Browserbase navigation-policy category slug.")
			}
		}
	}
	if !m.DomainOverrides.IsNull() && !m.DomainOverrides.IsUnknown() {
		if len(m.DomainOverrides.Elements()) > 500 {
			d.AddAttributeError(path.Root("domain_overrides"), "Too many domain overrides", "Use at most 500 overrides.")
		}
		for domain, x := range m.DomainOverrides.Elements() {
			if len(domain) > 253 || !hostname.MatchString(domain) {
				d.AddAttributeError(path.Root("domain_overrides"), "Invalid domain hostname", "Use lowercase ASCII hostnames without a trailing dot, scheme, path, wildcard or port. Use punycode for international domains.")
			}
			s := x.(types.String)
			if s.IsNull() || (!s.IsUnknown() && s.ValueString() != "allow" && s.ValueString() != "block") {
				d.AddAttributeError(path.Root("domain_overrides"), "Invalid domain decision", "Every domain must map to allow or block.")
			}
		}
	}
	return d
}

func (r *NavigationPolicyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m PolicyModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(validateModel(m)...)
}

func (m PolicyModel) fields(ctx context.Context) (client.PolicyFields, diag.Diagnostics) {
	var allowed, blocked []string
	var domains map[string]string
	var d diag.Diagnostics
	d.Append(m.AllowedCategories.ElementsAs(ctx, &allowed, false)...)
	d.Append(m.BlockedCategories.ElementsAs(ctx, &blocked, false)...)
	d.Append(m.DomainOverrides.ElementsAs(ctx, &domains, false)...)
	if allowed == nil {
		allowed = []string{}
	}
	if blocked == nil {
		blocked = []string{}
	}
	sort.Strings(allowed)
	sort.Strings(blocked)
	keys := make([]string, 0, len(domains))
	for k := range domains {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	overrides := make([]client.Override, 0, len(keys))
	for _, k := range keys {
		overrides = append(overrides, client.Override{Domain: k, Decision: domains[k]})
	}
	return client.PolicyFields{Name: m.Name.ValueString(), Description: m.Description.ValueString(), Enabled: m.Enabled.ValueBool(), DefaultDecision: m.DefaultDecision.ValueString(), UnknownDomainBehavior: m.UnknownDomainBehavior.ValueString(), AllowedCategories: allowed, BlockedCategories: blocked, DomainOverrides: overrides}, d
}
func fromAPI(ctx context.Context, p client.Policy) (PolicyModel, diag.Diagnostics) {
	var d diag.Diagnostics
	m := PolicyModel{ID: types.StringValue(p.ID), ProjectID: types.StringValue(p.ProjectID), Name: types.StringValue(p.Name), Description: types.StringValue(p.Description), Enabled: types.BoolValue(p.Enabled), DefaultDecision: types.StringValue(p.DefaultDecision), UnknownDomainBehavior: types.StringValue(p.UnknownDomainBehavior)}
	if p.ID == "" || p.ProjectID == "" {
		d.AddError("Invalid Browserbase policy response", "Policy ID or project ID is missing; inspect the remote resource before retrying.")
		return m, d
	}
	if p.AllowedCategories == nil {
		p.AllowedCategories = []string{}
	}
	if p.BlockedCategories == nil {
		p.BlockedCategories = []string{}
	}
	var sd diag.Diagnostics
	m.AllowedCategories, sd = types.SetValueFrom(ctx, types.StringType, p.AllowedCategories)
	d.Append(sd...)
	m.BlockedCategories, sd = types.SetValueFrom(ctx, types.StringType, p.BlockedCategories)
	d.Append(sd...)
	domains := map[string]string{}
	for _, o := range p.DomainOverrides {
		domains[o.Domain] = o.Decision
	}
	m.DomainOverrides, sd = types.MapValueFrom(ctx, types.StringType, domains)
	d.Append(sd...)
	return m, d
}

func (r *NavigationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m PolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, d := m.fields(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	p, err := r.client.Create(ctx, f)
	if err != nil {
		resp.Diagnostics.AddError("Create navigation policy", err.Error()+" Policy names are not unique; inspect remote policies before retrying an uncertain creation.")
		return
	}
	m, d = fromAPI(ctx, p)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *NavigationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m PolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !m.ProjectID.IsNull() && !m.ProjectID.IsUnknown() {
		if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Read navigation policy project", err.Error())
			return
		}
	}
	p, err := r.client.Read(ctx, m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read navigation policy", err.Error())
		return
	}
	m, d := fromAPI(ctx, p)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *NavigationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m PolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Update navigation policy project", err.Error())
		return
	}
	f, d := m.fields(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	p, err := r.client.Update(ctx, m.ID.ValueString(), f)
	if err != nil {
		resp.Diagnostics.AddError("Update navigation policy", err.Error())
		return
	}
	m, d = fromAPI(ctx, p)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *NavigationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m PolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete navigation policy project", err.Error())
		return
	}
	if err := r.client.Delete(ctx, m.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete navigation policy", err.Error())
	}
}
func (r *NavigationPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !policyUUID.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import ID", "Expected a navigation policy UUID, not a name or URL.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
