# SauceDemo UI tests (Task 1, Part 1)

Playwright tests for https://www.saucedemo.com. Each test runs as
`standard_user`, `problem_user` and `error_user`.

## Run (needs Node.js 20 or newer)

```
npm install
npm run setup
npm run test:saucedemo
npm run report
```

| Command | What it does |
| --- | --- |
| `npm run test:saucedemo` | The 6 test cases as all 3 users (18 runs) |
| `npm run test:headed` | Same, with the browser visible, for a live demo |
| `npm run test:options` | Extra: sort box checked as a one-choice group |
| `npm run report` | Opens the HTML report |

One user only: `npx playwright test saucedemo.spec --project=problem_user`

Screenshots are saved in `screenshots/`, named by user and test case.

**Red tests are expected** for `problem_user` and `error_user`. Those accounts
have bugs on purpose, and each failure is the evidence for a bug report.
`standard_user` should pass everything.
