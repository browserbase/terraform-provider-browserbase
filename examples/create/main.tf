terraform {
  required_version = ">= 1.11"
  required_providers {
    browserbase = {
      source  = "registry.terraform.io/browserbase/browserbase-policies-webhooks"
      version = "0.2.0-beta.1"
    }
  }
}

# Set BROWSERBASE_API_KEY in your environment. Do not put it in this file.
provider "browserbase" {}

resource "browserbase_navigation_policy" "research" {
  name                    = "Research browsing"
  description             = "Reviewed navigation rules managed with Terraform"
  enabled                 = true
  default_decision        = "block"
  unknown_domain_behavior = "block"

  allowed_categories = ["business", "technology"]
  blocked_categories = ["gambling", "malware", "phishing-scams"]
  domain_overrides = {
    "example.com"          = "allow"
    "internal.example.com" = "block"
  }
}

output "navigation_policy_id" {
  value = browserbase_navigation_policy.research.id
}
