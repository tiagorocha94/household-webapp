import { expect, test } from '@playwright/test';

test('the net worth page compares assets with credit and splits the assets', async ({
  page,
}, info) => {
  // Only the project that runs every module has all the parts (playwright.config.ts).
  test.skip(info.project.name !== 'all', 'not every module runs');
  await page.goto('/');
  await page.getByLabel('Username').fill('alex');
  await page.getByLabel('Password').fill('demo');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await page
    .getByRole('navigation', { name: 'Main' })
    .getByRole('link', { name: 'Net worth' })
    .click();

  const against = page.locator('section', {
    has: page.getByRole('heading', { name: /^Assets against credit/ }),
  });
  await expect(against.getByRole('img')).toBeVisible();
  await expect(against.getByRole('row')).toHaveCount(2); // assets and owed

  const parts = page.locator('section', {
    has: page.getByRole('heading', { name: /^What the assets are made of/ }),
  });
  await expect(parts.getByRole('img')).toBeVisible();
  await expect(parts.getByRole('row')).toHaveCount(4); // savings, investments, goals, cash
  await expect(parts.getByRole('row', { name: /Savings/ })).toContainText('%');
  await page.screenshot({ path: process.env.SHOT ?? 'networth.png', fullPage: true });
});
