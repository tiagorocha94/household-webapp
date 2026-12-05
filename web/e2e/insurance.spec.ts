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
  const payments = page.locator('section', {
    has: page.getByRole('heading', { name: 'Payments' }),
  });
  await expect(payments.getByRole('row')).toHaveCount(5); // header and four premiums

  // The policy links to its credit, whose real cost counts the four premiums of 38.00.
  await page.getByRole('link', { name: 'Car loan' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Car loan' })).toBeVisible();
  const linked = page.locator('section', {
    has: page.getByRole('heading', { name: 'Linked insurance' }),
  });
  await expect(linked.getByRole('row', { name: /Car insurance/ })).toBeVisible();
  await expect(linked.locator('.stat', { hasText: 'Insurance paid' })).toContainText('152');
  await expect(linked.locator('.stat', { hasText: 'Real cost' })).toBeVisible();
});
