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

# Replace these values with ALL of the existing policy's settings before apply.
# Omitted optional settings use defaults and may otherwise propose rule changes.
resource "browserbase_navigation_policy" "existing" {
  name                    = "Replace with existing policy name"
  description             = ""
  enabled                 = true
  default_decision        = "block"
  unknown_domain_behavior = "block"
  allowed_categories      = []
  blocked_categories      = []
  domain_overrides        = {}
}

# Import without creating a new policy:
# terraform import browserbase_navigation_policy.existing <existing-policy-uuid>
# Then inspect terraform state show, match configuration, and review terraform plan.
