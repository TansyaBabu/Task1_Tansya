import { test as base, expect, type Page } from '@playwright/test';

export type ShopOptions = { user: string };

// Published on the saucedemo.com login page for everyone to use.
export const PASSWORD = 'secret_sauce';

export const test = base.extend<ShopOptions>({
  user: ['standard_user', { option: true }],
});
export { expect };

export async function login(page: Page, user: string, password = PASSWORD) {
  await page.goto('/');
  await page.getByTestId('username').fill(user);
  await page.getByTestId('password').fill(password);
  await page.getByTestId('login-button').click();
}

export async function openShop(page: Page, user: string) {
  await login(page, user);
  await expect(page).toHaveURL(/inventory\.html/);
}

/** Opens the checkout form with one Backpack in the cart. */
export async function openCheckout(page: Page, user: string) {
  await openShop(page, user);
  await page.getByTestId('add-to-cart-sauce-labs-backpack').click();
  await page.getByTestId('shopping-cart-link').click();
  await page.getByTestId('checkout').click();
  await expect(page).toHaveURL(/checkout-step-one\.html/);
}

export async function shownPrices(page: Page) {
  const texts = await page.getByTestId('inventory-item-price').allTextContents();
  return texts.map((text) => Number(text.replace('$', '')));
}

export async function shownNames(page: Page) {
  return page.getByTestId('inventory-item-name').allTextContents();
}
