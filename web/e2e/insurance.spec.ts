import { expect, test } from '@playwright/test';

test('the insurance pages list the demo policies and their payments', async ({ page }, info) => {
  // Only the project that runs every module has insurance (playwright.config.ts).
  test.skip(info.project.name !== 'all', 'insurance does not run');
  await page.goto('/');
  await page.getByLabel('Username').fill('alex');
  await page.getByLabel('Password').fill('demo');
  await page.getByRole('button', { name: 'Sign in' }).click();

  await page
    .getByRole('navigation', { name: 'Main' })
    .getByRole('link', { name: 'Insurance' })
    .click();
  await expect(page.getByRole('heading', { level: 1, name: 'Insurance' })).toBeVisible();
  const active = page.locator('section', { has: page.getByRole('heading', { name: 'Active' }) });
  await expect(active.getByRole('row')).toHaveCount(3); // header, car and health
  await expect(active.getByRole('row', { name: /Car insurance/ })).toContainText('Car loan');

  await active.getByRole('link', { name: 'Car insurance' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Car insurance' })).toBeVisible();
  await expect(page.getByText('Required by the credit Car loan.')).toBeVisible();
  const payments = page.locator('section', {
    has: page.getByRole('heading', { name: 'Payments' }),
  });
  await expect(payments.getByRole('row')).toHaveCount(5); // header and four premiums
});
