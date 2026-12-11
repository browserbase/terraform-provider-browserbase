---
page_title: "Browserbase Navigation Policies & Webhooks Provider"
description: "Manage Browserbase navigation policies and webhook registrations."
---

# Browserbase Navigation Policies & Webhooks Provider

Community provider for navigation policies and webhook registrations. Uses existing public Browserbase APIs.
Use Terraform >=1.11 and one project API key per provider configuration.
The Registry source is `browserbase/browserbase-policies-webhooks`; `browserbase`
is the local name used in the examples and the resource type prefix.

```hcl
provider "browserbase" {} # BROWSERBASE_API_KEY
```

Optional `api_key` is sensitive and overrides the environment. Use sensitive,
ephemeral variables for provider aliases; see `examples/multi-project/main.tf`.
The API key determines the project; `project_id` is computed on resources.
This provider does not create projects, keys, roles, or project defaults.

Credentials are not resource state. Webhook signing secrets are state; protect
the state backend with encryption and access controls. See the webhook reference.

- [Navigation policy](resources/navigation_policy.md)
- [Webhook](resources/webhook.md)

## Installation

```hcl
terraform {
  required_version = ">= 1.11"
  required_providers {
    browserbase = {
      source = "browserbase/browserbase-policies-webhooks"
      version = "0.2.0-beta.1"
    }
  }
}
```

This provider is community-maintained and carries no Browserbase support SLA.
