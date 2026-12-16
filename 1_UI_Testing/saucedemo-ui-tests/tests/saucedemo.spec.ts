import { test, expect, login, openShop, openCheckout, shownPrices } from './shop';

// Pop-ups and script errors are printed, so they can go in the bug report.
test.beforeEach(({ page }, info) => {
  page.on('dialog', async (dialog) => {
    console.log(`[${info.project.name}] pop-up: ${dialog.message()}`);
    await dialog.accept();
  });
  page.on('pageerror', (error) => {
    console.log(`[${info.project.name}] script error: ${error.message}`);
  });
});

// Saves the final screen of every test, e.g. screenshots/problem_user-TC02.png
test.afterEach(async ({ page }, info) => {
  const id = info.title.slice(0, 4);
  await page.screenshot({ path: `screenshots/${info.project.name}-${id}.png` });
});

test('TC01 login (negative): wrong password is refused', async ({ page, user }) => {
  await login(page, user, 'wrong_password');
  await expect(page.getByTestId('error')).toContainText('Username and password do not match');
  await expect(page).not.toHaveURL(/inventory/);
});

test('TC02 sorting: price low to high', async ({ page, user }) => {
  await openShop(page, user);
  await page.getByTestId('product-sort-container').selectOption('lohi');
  await expect
    .poll(() => shownPrices(page))
    .toEqual([7.99, 9.99, 15.99, 15.99, 29.99, 49.99]);
});

test('TC03 cart: two added products are both in the cart', async ({ page, user }) => {
  await openShop(page, user);
  await page.getByTestId('add-to-cart-sauce-labs-backpack').click();
  await page.getByTestId('add-to-cart-sauce-labs-bolt-t-shirt').click();
  await expect(page.getByTestId('shopping-cart-badge')).toHaveText('2');
  await page.getByTestId('shopping-cart-link').click();
  await expect(page.getByTestId('inventory-item-name')).toHaveText([
    'Sauce Labs Backpack',
    'Sauce Labs Bolt T-Shirt',
  ]);
});

test('TC04 cart (negative): cart cannot be opened after logout', async ({ page, user }) => {
  await openShop(page, user);
  await page.getByRole('button', { name: 'Open Menu' }).click();
  await page.getByTestId('logout-sidebar-link').click();
  await expect(page.getByTestId('login-button')).toBeVisible();
  await page.goto('/cart.html');
  await expect(page.getByTestId('error')).toContainText(
    "You can only access '/cart.html' when you are logged in",
  );
});

test('TC05 checkout (negative): blank last name is refused', async ({ page, user }) => {
  await openCheckout(page, user);
  await page.getByTestId('firstName').fill('Test');
  await page.getByTestId('postalCode').fill('600001');
  await page.getByTestId('continue').click();
  await expect(page.getByTestId('error')).toContainText('Last Name is required');
  await expect(page).toHaveURL(/checkout-step-one/);
});

test('TC06 checkout: order is completed and the cart is emptied', async ({ page, user }, info) => {
  await openCheckout(page, user);
  await page.getByTestId('firstName').fill('Test');
  // Typed key by key, like a person, so a field that loses letters is caught.
  await page.getByTestId('lastName').pressSequentially('User');
  await page.getByTestId('postalCode').fill('600001');
  await page.screenshot({ path: `screenshots/${info.project.name}-TC06-form.png` });

  // "soft" records the failure and carries on, so later bugs are found too.
  await expect.soft(page.getByTestId('firstName')).toHaveValue('Test');
  await expect.soft(page.getByTestId('lastName')).toHaveValue('User');

  await page.getByTestId('continue').click();
  await expect(page).toHaveURL(/checkout-step-two/);
  await expect(page.getByTestId('subtotal-label')).toHaveText('Item total: $29.99');
  await expect(page.getByTestId('tax-label')).toHaveText('Tax: $2.40');
  await expect(page.getByTestId('total-label')).toHaveText('Total: $32.39');

  await page.getByTestId('finish').click();
  await expect(page.getByTestId('complete-header')).toHaveText('Thank you for your order!');
  await expect(page.getByTestId('shopping-cart-badge')).toHaveCount(0);
});
