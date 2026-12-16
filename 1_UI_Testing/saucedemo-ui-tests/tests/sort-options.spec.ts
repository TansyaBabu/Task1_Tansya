import { test, expect, openShop, shownNames, shownPrices } from './shop';

// The shop has no radio buttons. Its sort box follows the same rule as a radio
// group: exactly one option is chosen, and choosing another replaces it.
const options = [
  { value: 'za', label: 'Name (Z to A)' },
  { value: 'lohi', label: 'Price (low to high)' },
  { value: 'hilo', label: 'Price (high to low)' },
  { value: 'az', label: 'Name (A to Z)' },
];

test.beforeEach(async ({ page, user }) => {
  page.on('dialog', (dialog) => dialog.accept());
  await openShop(page, user);
});

test('OPT1 one option is chosen at the start: Name (A to Z)', async ({ page }) => {
  const sort = page.getByTestId('product-sort-container');
  await expect(sort.locator('option')).toHaveCount(4);
  await expect(sort.locator('option:checked')).toHaveText(['Name (A to Z)']);
});

test('OPT2 choosing an option replaces the last one and sorts the list', async ({ page }) => {
  const sort = page.getByTestId('product-sort-container');
  const names = await shownNames(page);
  const prices = await shownPrices(page);

  for (const { value, label } of options) {
    await test.step(label, async () => {
      await sort.selectOption(value);
      await expect(sort.locator('option:checked')).toHaveText([label]);
      await expect(page.getByTestId('active-option')).toHaveText(label);

      if (value === 'az' || value === 'za') {
        const wanted = [...names].sort((a, b) => a.localeCompare(b));
        if (value === 'za') wanted.reverse();
        await expect.poll(() => shownNames(page)).toEqual(wanted);
      } else {
        const wanted = [...prices].sort((a, b) => (value === 'lohi' ? a - b : b - a));
        await expect.poll(() => shownPrices(page)).toEqual(wanted);
      }
    });
  }
});
