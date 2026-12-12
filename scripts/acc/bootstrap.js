// Prepares a fresh Bitbucket DC for acceptance tests: a project, a group and
// an HTTP access token. Basic auth is off by default on recent Bitbucket
// versions, so this logs in through the web form with Playwright.
// Prints shell exports for the acceptance test environment.
const { chromium } = require('playwright');

const base = `http://localhost:${process.env.BITBUCKET_DC_PORT || 7990}`;
const password = process.env.BITBUCKET_DC_ADMIN_PASSWORD || 'acc-admin-password';
const project = process.env.BITBUCKET_DC_TEST_PROJECT || 'ACC';
const group = process.env.BITBUCKET_DC_TEST_GROUP || 'acc-group';

(async () => {
  const browser = await chromium.launch({ args: ['--no-proxy-server'] });
  const page = await browser.newPage();
  await page.goto(`${base}/login`);
  await page.getByLabel('Username').fill('admin');
  await page.getByLabel('Password', { exact: false }).first().fill(password);
  await Promise.all([page.waitForLoadState('networkidle'), page.getByRole('button', { name: 'Log in' }).click()]);

  // Group admin needs a fresh admin confirmation (websudo).
  await page.goto(`${base}/admin/groups`);
  const confirm = page.locator('input[type="password"]');
  if (await confirm.count()) {
    await confirm.first().fill(password);
    await confirm.first().press('Enter');
    await page.waitForLoadState('networkidle');
  }

  const result = await page.evaluate(async ({ project, group }) => {
    const h = { 'Content-Type': 'application/json', 'X-Atlassian-Token': 'no-check' };
    const p = await fetch('/rest/api/latest/projects', { method: 'POST', headers: h, body: JSON.stringify({ key: project, name: project }) });
    const g = await fetch(`/rest/api/latest/admin/groups?name=${encodeURIComponent(group)}`, { method: 'POST', headers: h });
    const t = await fetch('/rest/access-tokens/latest/users/admin', {
      method: 'PUT', headers: h,
      body: JSON.stringify({ name: `acc-${Date.now()}`, permissions: ['PROJECT_ADMIN', 'REPO_ADMIN'] }),
    });
    return { project: p.status, group: g.status, token: t.status, value: (await t.json()).token };
  }, { project, group });
  await browser.close();

  if (![201, 409].includes(result.project) || result.group !== 200 || result.token !== 200 || !result.value) {
    console.error(`bootstrap failed: project=${result.project} group=${result.group} token=${result.token}`);
    process.exit(1);
  }
  console.log(`export BITBUCKET_DC_URL=${base}`);
  console.log(`export BITBUCKET_DC_TOKEN=${result.value}`);
  console.log(`export BITBUCKET_DC_TEST_PROJECT=${project}`);
  console.log(`export BITBUCKET_DC_TEST_GROUP=${group}`);
})().catch((e) => { console.error(e.message); process.exit(1); });
