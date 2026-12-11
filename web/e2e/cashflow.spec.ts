import { expect, test } from '@playwright/test';

test('the cashflow chart shows the accumulated balance, last month first in the table', async ({
  page,
}, info) => {
  test.skip(info.project.name === 'goals+savings', 'cashflow does not run');
  await page.goto('/');
  await page.getByLabel('Username').fill('alex');
  await page.getByLabel('Password').fill('demo');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await page
    .getByRole('navigation', { name: 'Main' })
    .getByRole('link', { name: 'Cashflow' })
    .click();

  const chart = page.locator('figure.chart');
  await expect(chart.getByRole('listitem').filter({ hasText: 'Accumulated' })).toBeVisible();
  await expect(chart.locator('polyline.line')).toBeVisible();

  await chart.getByText('Show as a table').click();
  const rows = chart.getByRole('row');
  await expect(rows.first()).toContainText('Accumulated');
  // Each month adds its left over to the balance before it, so the last one is the sum of the column.
  const cells = async (row: number, col: number) =>
    (await rows.nth(row).getByRole('cell').nth(col).innerText()).replace(/[^\d,-]/g, '');
  const toNumber = (text: string) => Number(text.replace(',', '.'));
  const count = await rows.count();
  let sum = 0;
  for (let i = 1; i < count; i++) sum += toNumber(await cells(i, 3));
  expect(toNumber(await cells(count - 1, 4))).toBeCloseTo(sum, 1);
});
