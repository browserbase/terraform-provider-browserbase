// Run outside Terraform: the provider manages configuration, not session lifetime.
// Setup, required environment and live-session behavior: see README.md.
import {browserbase, Stagehand} from '@browserbasehq/stagehand';

function requiredEnvironment(name) {
  const value = process.env[name];
  if (!value?.trim()) throw new Error(`Set ${name} before running this example; see README.md.`);
  return value;
}

async function main() {
  // Validate every input before creating a live Browserbase session.
  const apiKey = requiredEnvironment('BROWSERBASE_API_KEY');
  const projectId = requiredEnvironment('BROWSERBASE_PROJECT_ID');
  const riskPolicyId = requiredEnvironment('BROWSERBASE_POLICY_ID');
  const nativeFetch = async (input, init) => fetch(input,
    init?.body && typeof init.body.pipe === 'function' ? {...init, duplex: 'half'} : init);
  const browser = await browserbase.launch({
    apiKey,
    projectId,
    timeout: 120,
    browserSettings: {riskPolicyId},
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
    try {
      await stagehand?.close();
    } finally {
      await browser.close();
    }
  }
}

if (process.argv.includes('--check')) {
  // Imports the pinned SDK without credentials, network calls or a browser.
  console.log('Session example dependencies loaded; no browser session created.');
} else {
  await main();
}
// Policy edits affect new sessions; an existing session retains its starting rules.
