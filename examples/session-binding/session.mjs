// Run outside Terraform: the provider manages configuration, not session lifetime.
// Requires @browserbasehq/stagehand@4.3.0; Node >=22.
// Set BROWSERBASE_POLICY_ID from `terraform output -raw navigation_policy_id`.
import {browserbase, Stagehand} from '@browserbasehq/stagehand';
const nativeFetch = async (input, init) => fetch(input,
  init?.body && typeof init.body.pipe === 'function' ? {...init, duplex: 'half'} : init);
const browser = await browserbase.launch({
  apiKey: process.env.BROWSERBASE_API_KEY,
  projectId: process.env.BROWSERBASE_PROJECT_ID,
  timeout: 120,
  browserSettings: {riskPolicyId: process.env.BROWSERBASE_POLICY_ID},
  clientOptions: {maxRetries: 0, fetch: nativeFetch},
});
let stagehand;
try {
  stagehand = await Stagehand.create({browser});
  const page = await browser.context.activePage();
  await page.goto('https://example.com/', {waitUntil: 'domcontentloaded', timeout: 25000});
  if (page.url().startsWith('https://www.browserbase.com/navigation-blocked')) {
    throw new Error('Navigation blocked by policy');
  }
  console.log(await page.title());
} finally {
  await stagehand?.close();
  await browser.close();
}
// Policy edits affect new sessions; an existing session retains its starting rules.
