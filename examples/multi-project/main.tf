terraform {
  required_version = ">= 1.11"
  required_providers {
    browserbase = {
      source  = "registry.terraform.io/browserbase/browserbase-policies-webhooks"
      version = "0.2.0-beta.1"
    }
  }
}

# Supply TF_VAR_project_a_key and TF_VAR_project_b_key through your secret manager.
# Ephemeral variables keep these credentials out of Terraform state/saved plans.
variable "project_a_key" {
  type      = string
  sensitive = true
  ephemeral = true
}
variable "project_b_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "browserbase" {
  alias   = "a"
  api_key = var.project_a_key
}
provider "browserbase" {
  alias   = "b"
  api_key = var.project_b_key
}

resource "browserbase_navigation_policy" "a" {
  provider         = browserbase.a
  name             = "Project A browsing"
  domain_overrides = { "example.com" = "allow" }
}
resource "browserbase_navigation_policy" "b" {
  provider         = browserbase.b
  name             = "Project B browsing"
  domain_overrides = { "example.org" = "allow" }
}
resource "browserbase_webhook" "a" {
  provider    = browserbase.a
  endpoint    = "https://your-service.example/project-a/browserbase"
  event_types = ["sessions.navigations.blocked"]
}
resource "browserbase_webhook" "b" {
  provider    = browserbase.b
  endpoint    = "https://your-service.example/project-b/browserbase"
  event_types = ["sessions.navigations.blocked"]
}

# CLI import uses the provider alias associated with this resource in configuration:
# terraform import browserbase_navigation_policy.b <project-b-policy-uuid>
