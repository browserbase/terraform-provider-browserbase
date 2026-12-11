# Browserbase Navigation Policies & Webhooks

Manage Browserbase navigation policies and webhook registrations as code, using
existing public APIs. Multiple projects use provider aliases with separate keys.
Community-maintained; not an official Browserbase provider or support commitment.

## Install

Terraform >=1.11 is required. Once this version is published to the Registry:

```hcl
terraform {
  required_version = ">= 1.11"
  required_providers {
    browserbase = {
      source  = "browserbase/browserbase-policies-webhooks"
      version = "0.2.0-beta.1"
    }
  }
}

# Supply BROWSERBASE_API_KEY through your environment or secret manager.
provider "browserbase" {}

resource "browserbase_navigation_policy" "portals" {
  name = "Invoice portals"
  domain_overrides = { "example.com" = "allow" }
}

resource "browserbase_webhook" "blocked" {
  endpoint    = "https://your-service.example/browserbase/events"
  event_types = ["sessions.navigations.blocked"]
}
```

Run `terraform init`, then review `terraform plan` before applying. Use an
evaluation project first. A prerelease must be selected explicitly by version.
Until publication, `make install-local` prints the project-local CLI config path;
set `TF_CLI_CONFIG_FILE` to that path to use the local mirror.

## Scope

The Registry provider is `browserbase/browserbase-policies-webhooks`. Examples
use `browserbase` as its local name, retaining the `browserbase_navigation_policy`
and `browserbase_webhook` resource types. This provider manages only the two
resource types below.

The earlier unpublished preview used `browserbase/browserbase`. If you have
preview state, back it up and follow the source migration instructions in
[the release procedure](RELEASE.md) before switching identities.

- Navigation policy create, read, update, delete, UUID import and drift detection.
- Webhook registration create, read, update, delete, UUID import and subscriptions.
- Independent provider configurations for separate projects.

No project-default assignment, project creation, SSO, members/roles, API-key
management, session resource, webhook receiver hosting or secret rotation.
The API key selects the project; `project_id` on each resource is computed.
Applications still bind policies using session `browserSettings.riskPolicyId`.

See [provider configuration](docs/index.md), [navigation policies](docs/resources/navigation_policy.md),
[webhooks](docs/resources/webhook.md) and [examples](examples).

## Credentials and state

`api_key` is sensitive and overrides `BROWSERBASE_API_KEY`. For multiple projects,
use the sensitive, ephemeral variables in `examples/multi-project`; keep keys out
of literal HCL and ordinary persistent variables. API keys are not resource state.

Webhook `signing_secret` **is stored in Terraform state**, even though ordinary
CLI output masks it. Protect state, backups and JSON output. Imports cannot
recover this secret; keep the receiver's existing secret in its secret store.
External secret rotation is not detected and can leave a stored value stale.

Match configuration before applying an imported resource. Creates are not
retried automatically: a timeout can happen after remote creation, so inspect
and import before retrying. Auth/network errors do not remove resources from
state. Existing resources verify their recorded project before mutation/refresh.

## Development

Go >=1.26; CI uses pinned Go 1.27.0 and Terraform 1.11.4 / 1.14.6.

```sh
make check
make test
make testacc
terraform fmt -check -recursive examples
```

Acceptance tests use real Terraform against local mock APIs and require no
Browserbase credentials. Alias tests launch isolated provider processes.

`validation/webhook-receiver.mjs` is a **test harness only; do not deploy it as a
production receiver**. It discards events outside its configured test conditions
and deliberately returns 503 for the first matching delivery to test retries and
deduplication. Its signature/retry self-tests run with `npm ci --ignore-scripts`
and `npm test` in `validation`. The provider does not host a receiver; use the
[Browserbase webhook guide](https://docs.browserbase.com/platform/webhooks/verifying-deliveries)
when implementing a production receiver.

For a runnable session-binding example, see
[its setup and environment instructions](examples/session-binding/README.md).

See [release procedure](RELEASE.md), [support](SUPPORT.md),
[provenance](PROVENANCE.md) and [MPL-2.0 license](LICENSE).
