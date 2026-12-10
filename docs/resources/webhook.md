---
page_title: "browserbase_webhook Resource"
description: "Manage a Browserbase webhook endpoint and subscriptions."
---

# browserbase_webhook

CRUD and import for project-scoped webhook registrations. This configures a
receiver URL; it does not host a receiver, invent event types, or manage deliveries.

```hcl
resource "browserbase_webhook" "events" {
  endpoint    = "https://your-service.example/browserbase/events"
  event_types = ["sessions.navigations.blocked"]
}
```

| Attribute | Type | Behavior |
|---|---|---|
| `endpoint` | string | Required HTTPS URL, max 2048 characters, unique per project; no credentials or fragment |
| `event_types` | set(string) | Required nonempty set; replaces subscriptions on update; API validates supported names |
| `id` | computed string | Webhook UUID |
| `project_id` | computed string | Owning project |
| `signing_secret` | computed sensitive string | Captured on create; stored in state, hidden in normal output; null after import |

The API returns a secret only at creation/rotation, never on read. Refresh and
updates retain the captured secret. Import cannot recover it and does not rotate
it. External rotation cannot be detected by this resource and can leave a stale
secret in state. Keep rotation and secret-store rollout as an explicit operational
step outside this version. Never derive a receiver's secret from an imported
resource's null value. Protect state, backups and machine-readable output.

```sh
terraform import browserbase_webhook.events <webhook-uuid>
```

Match endpoint and subscriptions before apply. A duplicate endpoint returns a
conflict; import it rather than retrying creation. Timeouts are not retried
because the remote create may have succeeded. Wrong-project credentials fail
instead of treating another project's webhook as deleted.

See [registering endpoints](https://docs.browserbase.com/platform/webhooks/registering-endpoints),
[event types](https://docs.browserbase.com/platform/webhooks/event-types), and
[verifying deliveries](https://docs.browserbase.com/platform/webhooks/verifying-deliveries).
