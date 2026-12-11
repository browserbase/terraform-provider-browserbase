// SPDX-License-Identifier: MPL-2.0
package provider

import (
	"context"
	"net/url"
	"sort"

	"github.com/browserbase/terraform-provider-browserbase-policies-webhooks/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type WebhookResource struct{ client *client.Client }
type WebhookModel struct {
	ID            types.String `tfsdk:"id"`
	ProjectID     types.String `tfsdk:"project_id"`
	Endpoint      types.String `tfsdk:"endpoint"`
	EventTypes    types.Set    `tfsdk:"event_types"`
	SigningSecret types.String `tfsdk:"signing_secret"`
}

var _ resource.Resource = &WebhookResource{}
var _ resource.ResourceWithImportState = &WebhookResource{}
var _ resource.ResourceWithValidateConfig = &WebhookResource{}

func NewWebhookResource() resource.Resource { return &WebhookResource{} }
func (r *WebhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}
func (r *WebhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manages a webhook endpoint and existing public event subscriptions. Never rotates its signing secret automatically.", Attributes: map[string]schema.Attribute{
		"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Description: "Webhook UUID, usable for import."},
		"project_id":     schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Description: "Authenticated owning project."},
		"endpoint":       schema.StringAttribute{Required: true, Description: "HTTPS delivery URL, at most 2048 characters; must be unique in its project."},
		"event_types":    schema.SetAttribute{Required: true, ElementType: types.StringType, Description: "Non-empty set of public Browserbase event types. Supplied values replace the subscription set."},
		"signing_secret": schema.StringAttribute{Computed: true, Sensitive: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Description: "Signing secret captured at creation, retained in Terraform state and redacted in normal output. Null after import because reads cannot recover it. Does not detect external rotation; never auto-rotates."},
	}}
}
func (r *WebhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func validateWebhook(m WebhookModel) diag.Diagnostics {
	var d diag.Diagnostics
	if !m.Endpoint.IsUnknown() && !m.Endpoint.IsNull() {
		s := m.Endpoint.ValueString()
		u, err := url.Parse(s)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || len(s) > 2048 {
			d.AddAttributeError(path.Root("endpoint"), "Invalid webhook endpoint", "Use an HTTPS URL with a host, no credentials/fragment, and at most 2048 characters.")
		}
	}
	if !m.EventTypes.IsUnknown() && !m.EventTypes.IsNull() {
		if len(m.EventTypes.Elements()) == 0 {
			d.AddAttributeError(path.Root("event_types"), "Missing event types", "Subscribe to at least one existing public event type.")
		}
		for _, v := range m.EventTypes.Elements() {
			s := v.(types.String)
			if s.IsNull() || (!s.IsUnknown() && s.ValueString() == "") {
				d.AddAttributeError(path.Root("event_types"), "Invalid event type", "Event names cannot be null or empty; the API validates supported names.")
			}
		}
	}
	return d
}
func (r *WebhookResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m WebhookModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(validateWebhook(m)...)
	}
}
func (m WebhookModel) fields(ctx context.Context) (client.WebhookFields, diag.Diagnostics) {
	var events []string
	d := m.EventTypes.ElementsAs(ctx, &events, false)
	sort.Strings(events)
	return client.WebhookFields{Endpoint: m.Endpoint.ValueString(), EventTypes: events}, d
}
func webhookFromAPI(ctx context.Context, w client.Webhook, secret types.String) (WebhookModel, diag.Diagnostics) {
	var d diag.Diagnostics
	m := WebhookModel{ID: types.StringValue(w.ID), ProjectID: types.StringValue(w.ProjectID), Endpoint: types.StringValue(w.Endpoint), SigningSecret: secret}
	if w.ID == "" || w.ProjectID == "" {
		d.AddError("Invalid webhook response", "Webhook/project ID missing; inspect remote resources before retrying.")
		return m, d
	}
	var sd diag.Diagnostics
	m.EventTypes, sd = types.SetValueFrom(ctx, types.StringType, w.EventTypes)
	d.Append(sd...)
	return m, d
}
func (r *WebhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m WebhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	f, d := m.fields(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	w, err := r.client.CreateWebhook(ctx, f)
	if err != nil {
		resp.Diagnostics.AddError("Create webhook", err.Error()+" An uncertain create is not retried; inspect/import an existing endpoint before retrying.")
		return
	}
	secret := types.StringNull()
	if w.Secret != "" {
		secret = types.StringValue(w.Secret)
	}
	m, d = webhookFromAPI(ctx, w, secret)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if w.Secret == "" {
		resp.Diagnostics.AddWarning("Signing secret unavailable", "Webhook created, but no signing secret was returned. Inspect the endpoint before retrying; the provider will not create another one or rotate it automatically.")
	}
}
func (r *WebhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m WebhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !m.ProjectID.IsNull() && !m.ProjectID.IsUnknown() {
		if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Read webhook project", err.Error())
			return
		}
	}
	w, err := r.client.ReadWebhook(ctx, m.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read webhook", err.Error())
		return
	}
	m, d := webhookFromAPI(ctx, w, m.SigningSecret)
	resp.Diagnostics.Append(d...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	}
}
func (r *WebhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m WebhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Update webhook project", err.Error())
		return
	}
	f, d := m.fields(ctx)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	w, err := r.client.UpdateWebhook(ctx, m.ID.ValueString(), f)
	if err != nil {
		resp.Diagnostics.AddError("Update webhook", err.Error())
		return
	}
	m, d = webhookFromAPI(ctx, w, m.SigningSecret)
	resp.Diagnostics.Append(d...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	}
}
func (r *WebhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m WebhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.VerifyProject(ctx, m.ProjectID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete webhook project", err.Error())
		return
	}
	if err := r.client.DeleteWebhook(ctx, m.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete webhook", err.Error())
	}
}
func (r *WebhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !policyUUID.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import ID", "Expected a webhook UUID.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
