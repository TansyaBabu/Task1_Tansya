# Task 1: UI, API and backend testing

By Tansya

| Part | Folder | Result |
| --- | --- | --- |
| 1. UI testing | [1_UI_Testing](1_UI_Testing) | 18 runs: 11 passed, 7 failed. 8 bugs reported |
| 2. API testing | [2_API_Testing](2_API_Testing) | 11 requests: 5 as expected, 6 different. 3 bugs reported |
| 3. Backend testing | [3_Backend_Testing](3_Backend_Testing) | 4 bookings: 3 missing rules reported |
| 4. Go API tests | [4_Go_API_Tests](4_Go_API_Tests) | 50 test cases: 47 passed, 3 failed |

The failures are expected. Each one shows a bug or a missing rule. The full bug
reports, with steps and screenshots, are in the document in each folder.

## 1. UI testing

Site: https://www.saucedemo.com. Tool: Playwright.

6 test cases (1 login, 1 sorting, 2 cart, 2 checkout), run as `standard_user`,
`problem_user` and `error_user`. 3 of them are negative.

| User | Passed | Bugs |
| --- | --- | --- |
| `standard_user` | 6 of 6 | None |
| `problem_user` | 3 of 6 | BUG-01 to BUG-03 |
| `error_user` | 2 of 6 | BUG-04 to BUG-08 |

Run it (needs Node.js 20 or newer):

```
cd 1_UI_Testing/saucedemo-ui-tests
npm install
npm run setup
npm run test:saucedemo
npm run report
```

## 2. API testing

API: https://restful-booker.herokuapp.com. Tool: Postman.

Log in, create, read, update and delete a booking, then try to break the API.

| Bug | Request | Expected | Actual |
| --- | --- | --- | --- |
| API-01 | Log in with a wrong password | 401 | 200 |
| API-02 | Create a booking without a first name | 400 | 500 |
| API-03 | Update a booking without a token | 401 | 403 |

The other 3 different codes match the API's own documentation, so they are
explained as notes in the document.

Run it: import `restful-booker.postman_collection.json` into Postman and send
the requests in order.

## 3. Backend testing

Same API as part 2. Each booking was created and then read back.

| Booking | Sent | Saved | Bug |
| --- | --- | --- | --- |
| 1. Normal | Price 150, correct dates | The same | None |
| 2. Negative price | -100 | -100 | BACK-01 |
| 3. Checkout before check-in | 20 to 10 January 2027 | The same wrong dates | BACK-02 |
| 4. Price is text | "abc" | null | BACK-03 |

Run it: import `restful-booker-backend.postman_collection.json` into Postman and
send the requests in order.

## 4. Go API tests

A small Go API. Each API is in its own file, with its test file next to it. Every
test case uses `t.Run`.

| API | Code | Test |
| --- | --- | --- |
| `POST /register` | `handlers/register.go` | `register_test.go` |
| `POST /login` | `handlers/login.go` | `login_test.go` |
| `POST /logout` | `handlers/logout.go` | `logout_test.go` |
| `GET /profile` | `handlers/profile.go` | `profile_test.go` |
| `PUT /password` | `handlers/change_password.go` | `change_password_test.go` |
| `GET /admin/users` (admin only) | `handlers/list_users.go` | `list_users_test.go` |
| Login and role checks | `middleware/permission.go` | `permission_test.go` |

Run it (needs Go 1.24 or newer):

```
cd 4_Go_API_Tests/go-api-testing
go test ./... -v
```

3 tests fail because the API does not have these rules yet. They are in
`handlers/missing_rules_test.go`.

| Missing rule | Expected | Actual |
| --- | --- | --- |
| Refuse a name of 1000 letters | 400 | 201 |
| New password must be different from the old one | 400 | 204 |
| Block login after 5 wrong passwords | 429 | 401 |

Screenshots of the terminal output are in the
[screenshots](4_Go_API_Tests/go-api-testing/screenshots) folder. The output is
long, so it is shown in parts. To save all of it in a text file, run this in
PowerShell:

```
go test ./... -v | Out-File -Encoding utf8 test-output.txt
```

## All bugs by type

| Type | Bugs | Count |
| --- | --- | --- |
| UI | BUG-01 to BUG-08 | 8 |
| API | API-01 to API-03 | 3 |
| Backend | BACK-01 to BACK-03 | 3 |

The 3 missing rules in part 4 are in my own practice API, so they are not counted
here.