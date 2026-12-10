# Provenance

Based on HashiCorp terraform-provider-scaffolding-framework, commit
`5b17d911ca3ca66b3a2a86824611e75d68e8b837`, licensed under MPL-2.0.
Provider registration, lifecycle structure and release automation were adapted
from that scaffold; source notices and the MPL-2.0 license are retained.

The provider wraps published Browserbase navigation-policy and webhook APIs.
Go dependencies are pinned in go.mod/go.sum. Stagehand and Standard Webhooks
are used only by examples/validation and are not provider runtime dependencies.
