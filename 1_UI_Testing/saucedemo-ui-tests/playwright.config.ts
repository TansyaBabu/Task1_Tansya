import { defineConfig, devices } from '@playwright/test';
import type { ShopOptions } from './tests/shop';

// Every test runs once per user.
const users = ['standard_user', 'problem_user', 'error_user'];

export default defineConfig<ShopOptions>({
  testDir: './tests',
  timeout: 30_000,
  expect: { timeout: 5_000 },
  workers: 2,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: 'https://www.saucedemo.com',
    testIdAttribute: 'data-test',
    trace: 'retain-on-failure',
  },
  projects: users.map((user) => ({
    name: user,
    use: { ...devices['Desktop Chrome'], user },
  })),
});
