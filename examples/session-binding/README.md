# Bind a navigation policy to a session

This example uses Stagehand 4.3.0 to create one Browserbase session, bind an
existing policy, navigate to `https://example.com/`, print the page title and
close the session. Terraform manages the policy separately.

## Prerequisites and installation

- Node.js **22.18.0 or newer** and npm (the pinned SDK's minimum Node version).
- A Browserbase project API key and its project ID.
- An enabled navigation policy in that same project which allows `example.com`.
  The policy in `examples/create` can provide this starting configuration.

From a clean checkout:

```sh
cd examples/session-binding
npm ci --ignore-scripts --no-audit --no-fund
npm run check
```

`npm run check` loads the pinned dependency without creating a browser, making
API requests or requiring credentials. No global npm installation is required.
The lockfile pins dependencies to public npm packages.

## Required environment

Set all three values through your shell or secret manager:

| Variable | Value |
| --- | --- |
| `BROWSERBASE_API_KEY` | The key for the project used by the example |
| `BROWSERBASE_PROJECT_ID` | That project's UUID |
| `BROWSERBASE_POLICY_ID` | The enabled policy's UUID, for example the `navigation_policy_id` Terraform output |

After applying a policy configuration, get its ID with
`terraform output -raw navigation_policy_id` from that configuration's directory.
Keep API keys out of source files, command history, issue reports and logs.

For bash/zsh, if your secret manager has already populated `BROWSERBASE_API_KEY`:

```sh
export BROWSERBASE_PROJECT_ID="<your-project-uuid>"
export BROWSERBASE_POLICY_ID="<your-policy-uuid>"
npm start
```

In PowerShell, use `$env:BROWSERBASE_PROJECT_ID="<your-project-uuid>"` and
`$env:BROWSERBASE_POLICY_ID="<your-policy-uuid>"`, with `BROWSERBASE_API_KEY`
already provided by your secret manager, then run `npm start`.

**`npm start` creates a live, billable Browserbase session.** Run it in a test
project when ready to evaluate the browser flow. The script validates the three
inputs before launch, makes no model calls, uses a 120-second session timeout,
and closes the browser even if navigation or Stagehand cleanup fails.
A blocked navigation produces an error instead of treating the block page as
successful content. This is an example of policy binding, not a full enforcement
or website-reliability test.

[Stagehand browser setup](https://docs.stagehand.dev/v4/configuration/browser)
· [Navigation policies](https://docs.browserbase.com/platform/browser/security/navigation-policies)
