# Community release procedure

Configured source: `registry.terraform.io/browserbase/browserbase`. Proposed first tag: `v0.2.0-beta.1`.
This source export is unpublished. Commands below are a release procedure,
not authorization to publish or an assertion that a Registry entry exists.

1. Confirm the namespace/repository owner, initial maintainer and public support
   wording. Create the public `terraform-provider-browserbase` repository under
   the chosen owner only after review. Preserve MPL notices.
2. Run the Tests workflow and require all six OS/Terraform jobs and the package
   smoke test to pass. Cross-compilation alone is not platform execution.
3. Configure repository variable `PROVIDER_SOURCE=registry.terraform.io/browserbase/browserbase`. Configure the
   `provider-release` environment with required reviewers before running releases.
4. Use a dedicated release-signing RSA key (the Registry does not accept ECC
   signing keys). Keep its private key/passphrase in protected release-environment
   secrets `GPG_PRIVATE_KEY` and `PASSPHRASE`; retain a controlled recovery copy.
   Add only its public key to the correct Terraform Registry namespace.
5. Create the reviewed `v0.2.0-beta.1` tag. Dispatch Prepare draft release with that
   tag, from the same revision containing the reviewed workflow. It reruns tests
   and builds a signed draft. Inspect five platform ZIPs, the protocol-6 manifest,
   SHA256SUMS and its binary detached GPG signature. Independently verify signature
   and hashes. Never replace assets on an already-published version.
6. After explicit publication approval, finalize the GitHub release and publish
   the provider through the Registry's GitHub-authorized Publish > Provider flow.
   The Registry requires a public repository and a finalized release.
7. In a clean directory with no local mirror override, run `terraform init` for
   `browserbase/browserbase` pinned to `0.2.0-beta.1`, validate the config, and confirm the
   lock file identifies the intended source/version. Only after that is Registry
   distribution validated. Any live evaluation is a separately bounded run.

Users migrating state from a preview identity must first back up state, install
this provider, run `terraform state replace-provider` with the old/new source,
and inspect the plan. Do not automatically rewrite customer state.

References: [HashiCorp publishing](https://developer.hashicorp.com/terraform/registry/providers/publishing)
and [source migration](https://developer.hashicorp.com/terraform/cli/commands/state/replace-provider).
