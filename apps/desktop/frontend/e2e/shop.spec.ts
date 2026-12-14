import { expect, test, type Page } from '@playwright/test';
import { newDataDir, startApp, type App } from './app';

// A whole day one, the way the owner does it: set up, add a product, find
// it, give udhaar, see the balance and the upload count. With a throwaway
// Postgres in PKS_E2E_DATABASE_URL it also connects the cloud copy, then
// restores the shop onto a second, empty "laptop" and opens it there.
const cloud = process.env['PKS_E2E_DATABASE_URL'] ?? '';
const password = 'Gulmohar#4417';
let apps: App[] = [];

test.afterEach(async () => {
  await Promise.all(apps.map((a) => a.stop()));
  apps = [];
});

async function setUp(page: Page): Promise<void> {
  await page.getByLabel('Your name').fill('Suresh Patel');
  await page.getByLabel('Login ID').fill('suresh');
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByLabel('Type the password again').fill(password);
  await page.getByRole('button', { name: 'Start using the app' }).click();
  await page.getByLabel('I have written it down').check();
  await page.getByRole('button', { name: 'Done' }).click();
}

async function openKhata(page: Page, name: string): Promise<void> {
  await page.keyboard.press('Alt+2');
  await page.getByRole('searchbox', { name: 'Whose khata?' }).fill(name);
  await page.keyboard.press('Enter');
}

const badge = (page: Page) => page.getByRole('complementary').getByRole('status');

test('day one at the counter, the cloud copy, and a restore onto a new laptop', async ({ page }) => {
  const shop = await startApp(newDataDir('shop'), 9251);
  apps.push(shop);
  await page.goto(shop.url);

  await test.step('set up the owner', async () => {
    await setUp(page);
    await expect(page.getByRole('heading', { name: 'Products' })).toBeVisible();
  });

  await test.step('add a product and find it with a one-letter slip', async () => {
    await page.getByRole('button', { name: 'Add product' }).click();
    await page.getByLabel('Product name').fill('Aashirvaad Atta');
    await page.getByLabel('Size').fill('5 kg');
    await page.getByLabel('Selling price').fill('245');
    await page.getByLabel('MRP').fill('260');
    await page.getByRole('button', { name: 'Save product' }).click();
    await expect(page.getByText('Aashirvaad Atta added')).toBeVisible();
    await page.getByRole('searchbox', { name: 'Search products' }).fill('ashirvaad');
    await expect(page.getByRole('main').getByText('Aashirvaad Atta').first()).toBeVisible();
    await expect(page.getByRole('main').getByText('₹245').first()).toBeVisible();
  });

  await test.step('give udhaar and see the balance', async () => {
    await openKhata(page, 'Ramesh');
    await page.getByLabel('Name', { exact: true }).fill('Ramesh');
    await page.locator('form').getByRole('button', { name: 'Add customer' }).click();
    const khata = page.getByRole('region', { name: 'Ramesh' });
    await khata.getByLabel('Amount').fill('330');
    await khata.getByRole('button', { name: 'Udhaar given' }).click();
    await page.getByRole('button', { name: /Save udhaar/ }).click();
    // Saved: the khata is back at the name search, ready for the next person.
    await expect(page.getByRole('option', { name: 'Ramesh Owes ₹330' })).toBeVisible();
    await expect(badge(page)).toContainText('4 changes to upload');
  });

  test.skip(cloud === '', 'set PKS_E2E_DATABASE_URL to a throwaway Postgres to test the cloud copy and restore');

  await test.step('connect the cloud copy; everything uploads', async () => {
    await page.getByRole('navigation', { name: 'Main' }).getByRole('button', { name: 'Settings' }).click();
    const card = page.getByRole('region', { name: 'Cloud copy' });
    await card.getByLabel('Connection string').fill(cloud);
    await card.getByRole('button', { name: 'Connect' }).click();
    await expect(badge(page)).toContainText('Saved in the cloud', { timeout: 60_000 });
  });

  await test.step('restore the shop onto an empty laptop', async () => {
    const laptop = await startApp(newDataDir('laptop'), 9252);
    apps.push(laptop);
    await page.goto(laptop.url);
    await page.getByRole('button', { name: 'Restore your shop from the cloud copy' }).click();
    await page.getByLabel('Connection string').fill(cloud);
    await page.getByRole('button', { name: 'Find my shop' }).click();
    // The newest shop comes first and is chosen.
    await expect(page.getByRole('radio').first()).toBeChecked();
    await page.getByRole('button', { name: 'Restore this shop' }).click();
    await expect(page.getByRole('heading', { name: 'Your shop is restored' })).toBeVisible({ timeout: 60_000 });
    await expect(page.getByText('1 customer, 1 khata entry and 1 product are back')).toBeVisible();
    await page.getByRole('button', { name: 'Restart the app' }).click();
    await laptop.exited;

    // The test build keeps secrets in memory only, so the saved connection
    // string comes back through the variable the real app also reads.
    const again = await startApp(laptop.dataDir, 9252, { PKS_DATABASE_URL: cloud });
    apps.push(again);
    await page.goto(again.url);
    await expect(page.getByText('Your shop is back from the cloud copy.')).toBeVisible();
    await setUp(page);
    await page.keyboard.press('Alt+2');
    await page.getByRole('searchbox', { name: 'Whose khata?' }).fill('Ramesh');
    await expect(page.getByRole('option', { name: 'Ramesh Owes ₹330' })).toBeVisible();
    await expect(badge(page)).toContainText('Saved in the cloud', { timeout: 60_000 });
  });
});
