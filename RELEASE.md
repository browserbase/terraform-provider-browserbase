# Maintainer release procedure

- Repository: https://github.com/browserbase/terraform-provider-browserbase
- Intended repository name: `terraform-provider-browserbase-policies-webhooks`
- Provider source: `registry.terraform.io/browserbase/browserbase-policies-webhooks`
- Initial maintainer: [Alex Qiu (@aq17)](https://github.com/aq17)
- First planned version: `0.2.0-beta.1`

An organization ruleset currently blocks the repository rename. An organization
admin must enable the rename before the first release; the release identity check
intentionally rejects the old repository name.

The provider has not been published to the Terraform Registry. There is no
release tag or GitHub release yet. The manual release workflow prepares a signed
**draft**; publishing the draft and registering the provider are separate steps.

## Review and validate

1. Merge reviewed changes through a pull request. The repository requires one
   approving review; do not bypass the organization rules.
2. Require the Tests workflow to pass on the exact revision being released:
   six Linux/macOS/Windows and Terraform-version jobs, plus package checks.
3. Check the version, changelog, Registry documentation, support scope and
   examples. Keep prerelease versions explicit in installation examples.

## Configure signing and Registry access

The initial maintainer coordinates signing-key custody and Registry access.
Before the first release:

- Set repository variable `PROVIDER_SOURCE=registry.terraform.io/browserbase/browserbase-policies-webhooks`.
- Configure the `provider-release` environment with required reviewers.
- Create or select a dedicated release-signing RSA key under the organization's
  key-management policy. The Registry does not accept ECC signing keys.
- Store the private key and passphrase in the organization's approved secret
  manager and controlled recovery backup. Record its fingerprint, responsible
  custodian and recovery procedure there; keep secret material out of Git,
  issues, logs and documentation.
- Configure protected release-environment secrets `GPG_PRIVATE_KEY` and
  `PASSPHRASE`. Add only the public key to the Browserbase Registry namespace.
  This requires namespace administration or HCP Manage public providers access.
- Before signing a release, confirm the custodian can recover the key and
  document how a compromised key would be replaced in the Registry and CI.

The protected `provider-release` environment and `PROVIDER_SOURCE` variable are
configured in GitHub. Signing secrets and Registry namespace access still need
to be configured or confirmed before running the signed draft workflow.

## Prepare and inspect a draft

1. Create the reviewed version tag, initially `v0.2.0-beta.1`.
2. Dispatch **Prepare draft release** with that tag from the same revision
   containing the reviewed workflow. It reruns tests and creates a signed draft.
3. Inspect the five platform ZIPs, protocol-6 manifest, SHA256SUMS and binary
   detached GPG signature. Independently verify the signature and hashes.
4. Keep the release in draft until review is complete. Never modify or replace
   assets of a version that has already been published; release a new version.

## Publish and verify

1. Finalize the reviewed GitHub release, then use the Registry's
   **Publish > Provider** flow to register the repository under `browserbase`.
   The Registry requires a public repository and finalized release assets.
2. In a clean directory without a filesystem mirror override, run `terraform init`
   with `browserbase/browserbase-policies-webhooks` pinned to the released version. Confirm the
   source/version in the lock file and validate the configuration.
3. Record the release and CI links. Any live resource evaluation should use a
   designated test project, bounded resources and explicit cleanup.

Users migrating preview state must first back it up, install the new provider,
run `terraform state replace-provider` with the old/new sources, and inspect the
plan. Do not automatically rewrite customer state.

For state created with the original unpublished preview, the explicit command is:

```sh
terraform state replace-provider \
  registry.terraform.io/browserbase/browserbase \
  registry.terraform.io/browserbase/browserbase-policies-webhooks
```

References: [publishing requirements](https://developer.hashicorp.com/terraform/registry/providers/publishing),
[namespace permissions](https://developer.hashicorp.com/terraform/cloud-docs/public-namespace)
and [source migration](https://developer.hashicorp.com/terraform/cli/commands/state/replace-provider).
