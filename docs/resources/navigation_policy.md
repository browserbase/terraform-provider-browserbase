---
page_title: "browserbase_navigation_policy Resource"
description: "Manage an existing Browserbase navigation-policy object."
---

# browserbase_navigation_policy

Creates, reads, updates, deletes, and imports navigation policies in the key's project.
It does not assign project defaults or manage sessions.

```hcl
resource "browserbase_navigation_policy" "example" {
  name = "Invoice portals"
  domain_overrides = { "example.com" = "allow" }
}
```

| Attribute | Type | Required / default |
|---|---|---|
| `name` | string | Required, 1–128 characters |
| `description` | string | Empty, maximum 1024 characters |
| `enabled` | bool | `true` |
| `default_decision` | string | `block`; `allow` or `block` |
| `unknown_domain_behavior` | string | `block`; `allow` or `block` |
| `allowed_categories` | set(string) | Empty, published category slugs |
| `blocked_categories` | set(string) | Empty, published category slugs |
| `domain_overrides` | map(string) | Empty, maximum 500 hostnames -> allow/block |
| `id` | computed string | Policy UUID |
| `project_id` | computed string | Owning project |

Use canonical lowercase ASCII hostnames without trailing dots, URL schemes,
paths, ports, or wildcards; use punycode for international names. Sets/maps ignore
ordering. `[]` and `{}` clear rules. Omitting optional values restores defaults.

Bind `id` to session `browserSettings.riskPolicyId`. Session creation requires an
enabled policy in that project. Existing sessions keep a policy snapshot. This
controls navigations, not every network request. See [policy semantics](https://docs.browserbase.com/platform/browser/security/navigation-policies).

```sh
terraform import browserbase_navigation_policy.example <policy-uuid>
```

Match all imported settings in configuration before apply. A project-default
policy can be imported, but the API rejects disabling/deleting it until its
assignment is changed outside this provider. A wrong-project key fails refresh
rather than silently deleting state. Only a verified-project resource 404 drops
state; authentication, network, and rate-limit failures return diagnostics.
