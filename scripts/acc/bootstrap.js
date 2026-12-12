// Prepares a fresh Bitbucket DC for acceptance tests: a project, a group and
// a repository, a licensed user and an HTTP access token. Basic auth is off by default on recent Bitbucket
// versions, so this logs in through the web form with Playwright.
// Prints shell exports for the acceptance test environment.
const { chromium } = require('playwright');

const base = `http://localhost:${process.env.BITBUCKET_DC_PORT || 7990}`;
const password = process.env.BITBUCKET_DC_ADMIN_PASSWORD || 'acc-admin-password';
const project = process.env.BITBUCKET_DC_TEST_PROJECT || 'ACC';
const group = process.env.BITBUCKET_DC_TEST_GROUP || 'acc-group';
const repo = process.env.BITBUCKET_DC_TEST_REPO || 'acc-repo';
const user = process.env.BITBUCKET_DC_TEST_USER || 'acc-user';
// The test user never logs in; its password only has to satisfy Bitbucket.
const userPassword = require('crypto').randomBytes(18).toString('base64url');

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

  const result = await page.evaluate(async ({ project, group, repo, user, userPassword }) => {
    const h = { 'Content-Type': 'application/json', 'X-Atlassian-Token': 'no-check' };
    const p = await fetch('/rest/api/latest/projects', { method: 'POST', headers: h, body: JSON.stringify({ key: project, name: project }) });
    const g = await fetch(`/rest/api/latest/admin/groups?name=${encodeURIComponent(group)}`, { method: 'POST', headers: h });
    const r = await fetch(`/rest/api/latest/projects/${project}/repos`, { method: 'POST', headers: h, body: JSON.stringify({ name: repo }) });
    const q = new URLSearchParams({ name: user, password: userPassword, displayName: 'Acceptance User', emailAddress: `${user}@example.test`, addToDefaultGroup: 'false', notify: 'false' });
    const u = await fetch(`/rest/api/latest/admin/users?${q}`, { method: 'POST', headers: h });
    // Branch permission exemptions only accept licensed users.
    const l = await fetch(`/rest/api/latest/admin/permissions/users?${new URLSearchParams({ name: user, permission: 'LICENSED_USER' })}`, { method: 'PUT', headers: h });
    const t = await fetch('/rest/access-tokens/latest/users/admin', {
      method: 'PUT', headers: h,
      body: JSON.stringify({ name: `acc-${Date.now()}`, permissions: ['PROJECT_ADMIN', 'REPO_ADMIN'] }),
    });
    return { project: p.status, group: g.status, repo: r.status, user: u.status, licensed: l.status, token: t.status, value: (await t.json()).token };
  }, { project, group, repo, user, userPassword });
  await browser.close();

  const ok = [201, 409].includes(result.project) && result.group === 200 && [201, 409].includes(result.repo)
    && [200, 204].includes(result.user) && result.licensed === 204 && result.token === 200 && result.value;
  if (!ok) {
    console.error(`bootstrap failed: project=${result.project} group=${result.group} repo=${result.repo} user=${result.user} licensed=${result.licensed} token=${result.token}`);
    process.exit(1);
  }
  console.log(`export BITBUCKET_DC_URL=${base}`);
  console.log(`export BITBUCKET_DC_TOKEN=${result.value}`);
  console.log(`export BITBUCKET_DC_TEST_PROJECT=${project}`);
  console.log(`export BITBUCKET_DC_TEST_GROUP=${group}`);
  console.log(`export BITBUCKET_DC_TEST_REPO=${repo}`);
  console.log(`export BITBUCKET_DC_TEST_USER=${user}`);
})().catch((e) => { console.error(e.message); process.exit(1); });
