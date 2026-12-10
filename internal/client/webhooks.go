// SPDX-License-Identifier: MPL-2.0
package client

import (
	"context"
	"net/http"
	"net/url"
)

type WebhookFields struct {
	Endpoint   string   `json:"endpoint"`
	EventTypes []string `json:"eventTypes"`
}
type Webhook struct {
	WebhookFields
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Secret    string `json:"secret,omitempty"`
}

func (c *Client) CreateWebhook(ctx context.Context, in WebhookFields) (Webhook, error) {
	var out Webhook
	err := c.request(ctx, http.MethodPost, "/webhooks", in, &out)
	return out, err
}
func (c *Client) ReadWebhook(ctx context.Context, id string) (Webhook, error) {
	var out Webhook
	err := c.request(ctx, http.MethodGet, "/webhooks/"+url.PathEscape(id), nil, &out)
	return out, err
}
func (c *Client) UpdateWebhook(ctx context.Context, id string, in WebhookFields) (Webhook, error) {
	var out Webhook
	err := c.request(ctx, http.MethodPatch, "/webhooks/"+url.PathEscape(id), in, &out)
	return out, err
}
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	err := c.request(ctx, http.MethodDelete, "/webhooks/"+url.PathEscape(id), nil, nil)
	if IsNotFound(err) {
		return nil
	}
	return err
}
