terraform {
  required_version = ">= 1.11"
  required_providers {
    browserbase = {
      source  = "registry.terraform.io/browserbase/browserbase-policies-webhooks"
      version = "0.2.0-beta.1"
    }
  }
}

provider "browserbase" {}

# Replace with an HTTPS endpoint that you control before apply.
resource "browserbase_webhook" "navigation" {
  endpoint    = "https://your-service.example/browserbase/events"
  event_types = ["sessions.navigations.blocked"]
}

# Sensitive output hides it in normal output; state still contains the secret.
output "webhook_signing_secret" {
  value     = browserbase_webhook.navigation.signing_secret
  sensitive = true
}

# Adopt an existing endpoint (does not rotate its secret):
# terraform import browserbase_webhook.navigation <webhook-uuid>
# Imported signing_secret is null: retain the secret in your existing secret store.
