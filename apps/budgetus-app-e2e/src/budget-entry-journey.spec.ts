import { expect, test, type Page } from '@playwright/test';
import path from 'node:path';

const required = (name: string): string => {
  const value = process.env[name]?.trim();
  if (!value)
    throw new Error(`${name} is required for the real Budgetus journey`);
  return value;
};

async function fillEntry(
  page: Page,
  title: string,
  amount: string,
): Promise<void> {
  await page.locator('ion-input[label="Title"] input').fill(title);
  await page.locator('ion-input[label="Amount"] input').fill(amount);
  await page.locator('ion-input[label="Starts"] input').fill('2026-09-01');
}

test('real @authenticated salary and mortgage -> detail -> correction history -> outlook', async ({
  page,
}) => {
  const email = required('BUDGETUS_E2E_EMAIL');
  const password = required('BUDGETUS_E2E_PASSWORD');
  const spaceID = required('BUDGETUS_E2E_SPACE_ID');
  const apiBase = required('BUDGETUS_E2E_API_BASE');
  const screenshotDir = process.env['BUDGETUS_E2E_SCREENSHOT_DIR']?.trim();
  const stamp = Date.now();
  const pageErrors: string[] = [];
  page.on('pageerror', (error) => pageErrors.push(String(error)));
  page.on('requestfailed', (request) => {
    if (request.url().includes('/budgetus/'))
      pageErrors.push(
        `request failed: ${request.url()} ${request.failure()?.errorText ?? ''}`,
      );
  });
  page.on('console', (message) => {
    if (message.type() === 'error') pageErrors.push(message.text());
  });

  await page.goto(`/login?apiBase=${encodeURIComponent(apiBase)}`);
  await page.locator('ion-segment-button[value="in"]').click();
  await page.locator('ion-input[name="email"] input').fill(email);
  await page.locator('ion-input[type="password"] input').fill(password);
  await page.getByRole('button', { name: /Sign in.*with password/ }).click();
  await page.waitForURL((url) => !url.pathname.includes('/login'));

  const spaceRow = page
    .locator(`sneat-spaces-list [href*="${spaceID}"]`)
    .first();
  await expect(spaceRow).toBeVisible({ timeout: 15_000 });
  await spaceRow.click();
  await page.waitForURL(new RegExp(`/space/[^/]+/${spaceID}/budget$`));
  const budgetUrl = new URL(page.url()).pathname;
  try {
    await expect(page.getByText('Your known financial outlook')).toBeVisible({
      timeout: 15_000,
    });
  } catch (error) {
    throw new Error(
      `${String(error)}\nURL: ${page.url()}\nPage errors: ${pageErrors.join('; ')}`,
      { cause: error },
    );
  }

  const salary = `Acceptance salary ${stamp}`;
  await page.goto(
    `/space/family/${spaceID}/new-entry?apiBase=${encodeURIComponent(apiBase)}`,
  );
  await expect(
    page.getByText('Add known item', { exact: true }).first(),
  ).toBeVisible();
  await fillEntry(page, salary, '3456.78');
  await page.locator('ion-select[label="Direction"]').click();
  await page.getByRole('radio', { name: 'Income' }).click();
  await page.getByRole('button', { name: 'OK' }).click();
  const salaryResponse = page.waitForResponse(
    (response) =>
      response.url().includes('/v0/budgetus/entries_save') &&
      response.request().method() === 'POST',
    { timeout: 15_000 },
  );
  await page
    .locator('ion-button')
    .filter({ hasText: 'Save known item' })
    .click();
  let savedSalaryResponse;
  try {
    savedSalaryResponse = await salaryResponse;
  } catch (error) {
    const visibleError = await page
      .locator('ion-text[color="danger"]')
      .allTextContents();
    throw new Error(
      `Salary request was not sent. UI: ${visibleError.join(' | ')}. Browser: ${pageErrors.join(' | ')}`,
      { cause: error },
    );
  }
  expect((await savedSalaryResponse.json()).revision).toBe(1);
  await expect(page.getByText(salary, { exact: true })).toBeVisible();
  const salaryUrl = page.url();
  await page.reload();
  await expect(page).toHaveURL(salaryUrl);
  await expect(page.getByText(salary, { exact: true })).toBeVisible();

  await page.locator('ion-button').filter({ hasText: 'Correct entry' }).click();
  await page.locator('ion-input[label="Amount"] input').fill('3500.01');
  await page
    .locator('ion-textarea[label="Correction reason"] textarea')
    .fill('Payroll correction');
  const correctionResponse = page.waitForResponse(
    (response) =>
      response.url().includes('/v0/budgetus/entries_save') &&
      response.request().method() === 'POST',
  );
  await page
    .locator('ion-button')
    .filter({ hasText: 'Save correction' })
    .click();
  expect((await (await correctionResponse).json()).revision).toBe(2);
  await page.waitForURL((url) => !url.pathname.endsWith('/edit'));
  await expect(
    page.locator('ion-title').filter({ hasText: 'Correct known item' }),
  ).toBeHidden();
  await expect(
    page.getByRole('paragraph').filter({ hasText: 'Payroll correction' }),
  ).toBeVisible();
  await expect(page.getByText('Revision 2', { exact: true })).toBeVisible();
  if (screenshotDir)
    await page.screenshot({
      path: path.join(screenshotDir, 'budgetus-correction-history.png'),
      fullPage: true,
    });

  await page.goto(
    `/space/family/${spaceID}/new-entry?apiBase=${encodeURIComponent(apiBase)}`,
  );
  const mortgage = `Acceptance mortgage ${stamp}`;
  await fillEntry(page, mortgage, '1450.25');
  const mortgageResponse = page.waitForResponse(
    (response) =>
      response.url().includes('/v0/budgetus/entries_save') &&
      response.request().method() === 'POST',
  );
  await page
    .locator('ion-button')
    .filter({ hasText: 'Save known item' })
    .click();
  expect((await (await mortgageResponse).json()).revision).toBe(1);
  await page.goto(`${budgetUrl}?apiBase=${encodeURIComponent(apiBase)}`);
  await expect(
    page.locator('ion-item[href]').filter({ hasText: salary }),
  ).toBeVisible({
    timeout: 15_000,
  });
  await expect(
    page.locator('ion-item[href]').filter({ hasText: mortgage }),
  ).toBeVisible({ timeout: 15_000 });
  await expect(
    page.getByText('Known expected', { exact: true }).first(),
  ).toBeVisible();
  if (screenshotDir)
    await page.screenshot({
      path: path.join(screenshotDir, 'budgetus-persisted-outlook.png'),
      fullPage: true,
    });
});
