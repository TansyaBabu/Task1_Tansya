# Task 1: UI, API and backend testing

By Tansya

| Part | Folder | Result |
| --- | --- | --- |
| [1. UI testing](#1-ui-testing) | [1_UI_Testing](1_UI_Testing) | 18 runs: 11 passed, 7 failed. 8 bugs reported |
| [2. API testing](#2-api-testing) | [2_API_Testing](2_API_Testing) | 11 requests: 5 as expected, 6 different. 3 bugs reported |
| [3. Backend testing](#3-backend-testing) | [3_Backend_Testing](3_Backend_Testing) | 4 bookings: 3 missing rules reported |
| [4. Go API tests](#4-go-api-tests) | [4_Go_API_Tests](4_Go_API_Tests) | 50 test cases: 47 passed, 3 failed |
| [All bugs by type](#all-bugs-by-type) | | 8 UI, 3 API, 3 Backend |

The failures are expected. Each one shows a bug or a missing rule.

## 1. UI testing

Six test cases for www.saucedemo.com (1 login, 1 sorting, 2 cart, 2 checkout; 3 are negative) and eight bug reports for problem_user and error_user.

**Result: 11 passed, 7 failed.** All 18 runs (6 test cases × 3 users) were done on the live site with Playwright on 16 December 2026. The 7 failures are covered by the eight bug reports below.

### Test cases

Password for all users: secret_sauce. Run every case as standard_user, problem_user and error_user, starting in a fresh private window.

| ID | Title | Type | Steps | Test data | Expected result |
|---|---|---|---|---|---|
| TC01 | Login with a wrong password | Negative | 1\. Open the site. 2. Enter the username and a wrong password. 3. Click Login. | Password: wrong_password | Error "Username and password do not match any user in this service". The shop stays closed. |
| TC02 | Sort by price, low to high | Positive | 1\. Log in. 2. Choose Price (low to high) in the sort box. | None | Prices in order: \$7.99, \$9.99, \$15.99, \$15.99, \$29.99, \$49.99. |
| TC03 | Add two products to the cart | Positive | 1\. Log in. 2. Add the Backpack. 3. Add the Bolt T-Shirt. 4. Open the cart. | Sauce Labs Backpack, Sauce Labs Bolt T-Shirt | Cart badge shows 2. Both products are listed. |
| TC04 | Open the cart after logging out | Negative | 1\. Log in. 2. Log out from the menu. 3. Go to /cart.html in the address bar. | URL: /cart.html | Login page with "You can only access '/cart.html' when you are logged in." |
| TC05 | Check out with a blank last name | Negative | 1\. Log in and add the Backpack. 2. Open the cart and click Checkout. 3. Fill in first name and postal code only. 4. Click Continue. | First name: Test. Postal code: 600001 | Error "Last Name is required". The form stays open. |
| TC06 | Complete an order | Positive | 1\. Log in and add the Backpack. 2. Open the cart and click Checkout. 3. Fill in all three fields and click Continue. 4. Check the total. 5. Click Finish. | Test, User, 600001 | Item total \$29.99, tax \$2.40, total \$32.39. "Thank you for your order!" appears and the cart is empty. |

### Results by user

Passed: standard_user 6 of 6, problem_user 3 of 6 and error_user 2 of 6.

| Test case | standard_user | problem_user | error_user |
|---|---|---|---|
| TC01 Wrong password | Pass | Pass | Pass |
| TC02 Sort by price | Pass | Fail: BUG-01 | Fail: BUG-04 |
| TC03 Add two products | Pass | Fail: BUG-02 | Fail: BUG-05 |
| TC04 Cart after logout | Pass | Pass | Pass |
| TC05 Blank last name | Pass | Pass | Fail: BUG-07 |
| TC06 Complete an order | Pass | Fail: BUG-03 | Fail: BUG-06, BUG-08 |

### Bug reports

All eight are **UI** bugs. Environment for each: https://www.saucedemo.com, Chromium (Playwright 1.66.0) on Windows, normal customer role.

#### BUG-01: Sorting does nothing for problem_user

- **Found by:** TC02, as problem_user
- **Severity / priority:** Medium / Medium
- **Steps:** 1. Log in as problem_user. 2. Choose Price (low to high) in the sort box.
- **Expected:** Products are listed from \$7.99 to \$49.99.
- **Actual:** The order does not change and the box still says Name (A to Z). No message is shown.
- **Screenshot:** problem_user-TC02.png

![BUG-01: Products are still sorted by name after choosing price](images/ui/BUG-01.png)

#### BUG-02: Bolt T-Shirt cannot be added to the cart for problem_user

- **Found by:** TC03, as problem_user
- **Severity / priority:** High / High
- **Steps:** 1. Log in as problem_user. 2. Click Add to cart on the Backpack. 3. Click Add to cart on the Bolt T-Shirt.
- **Expected:** The badge shows 2 and both buttons change to Remove.
- **Actual:** The badge stays at 1. The Bolt T-Shirt button still says Add to cart, with no message.
- **Screenshot:** problem_user-TC03.png

![BUG-02: The cart badge shows 1 and the Bolt T-Shirt still says Add to cart](images/ui/BUG-02.png)

#### BUG-03: Typing a last name overwrites the first name for problem_user

- **Found by:** TC06, as problem_user
- **Severity / priority:** Critical / High. This user can never complete an order.
- **Steps:** 1. Log in as problem_user, add the Backpack and go to checkout. 2. Type Test as first name. 3. Type User as last name. 4. Type 600001 and click Continue.
- **Expected:** Each field keeps its own text and the order overview opens.
- **Actual:** After typing User in Last Name, First Name changes from Test to "r" and Last Name stays empty. Continue shows "Last Name is required".
- **Screenshot:** problem_user-TC06.png

![BUG-03: First Name shows r, Last Name is empty and an error is shown](images/ui/BUG-03.png)

#### BUG-04: Sorting shows an error pop-up for error_user

- **Found by:** TC02, as error_user
- **Severity / priority:** Medium / Medium
- **Steps:** 1. Log in as error_user. 2. Choose Price (low to high) in the sort box.
- **Expected:** Products are listed from \$7.99 to \$49.99.
- **Actual:** A pop-up says "Sorting is broken! This error has been reported to Backtrace." The order does not change.
- **Screenshot:** error_user-TC02-popup.png

![BUG-04: Pop-up: Sorting is broken](images/ui/BUG-04.png)

#### BUG-05: Bolt T-Shirt cannot be added to the cart for error_user

- **Found by:** TC03, as error_user
- **Severity / priority:** High / High
- **Steps:** 1. Log in as error_user and open DevTools (F12), Console tab. 2. Click Add to cart on the Backpack. 3. Click Add to cart on the Bolt T-Shirt.
- **Expected:** The badge shows 2.
- **Actual:** The badge stays at 1. The console shows "Failed to add item to the cart." The user sees no message.
- **Screenshot:** error_user-TC03.png

![BUG-05: The cart badge shows 1 and the Bolt T-Shirt still says Add to cart](images/ui/BUG-05.png)

#### BUG-06: Last Name cannot be typed for error_user

- **Found by:** TC06, as error_user
- **Severity / priority:** High / High
- **Steps:** 1. Log in as error_user, add the Backpack and go to checkout. 2. Type User in Last Name.
- **Expected:** The field shows User.
- **Actual:** The field stays empty. Each key press causes a script error: "Cannot read properties of undefined (reading 'value')".
- **Screenshot:** error_user-TC06-form.png

![BUG-06: Last Name is empty after typing](images/ui/BUG-06.png)

#### BUG-07: Checkout accepts a blank last name for error_user

- **Found by:** TC05, as error_user
- **Severity / priority:** High / Medium
- **Steps:** 1. Log in as error_user, add the Backpack and go to checkout. 2. Fill in first name and postal code only. 3. Click Continue.
- **Expected:** Error "Last Name is required" and the form stays open.
- **Actual:** No error. The order overview opens without a last name.
- **Screenshot:** error_user-TC05.png

![BUG-07: The order overview opened without a last name](images/ui/BUG-07.png)

#### BUG-08: Finish does not complete the order for error_user

- **Found by:** TC06, as error_user
- **Severity / priority:** Critical / High. This user can never complete an order.
- **Steps:** 1. Log in as error_user, add the Backpack and go to checkout. 2. Fill in the form and click Continue. 3. Click Finish.
- **Expected:** "Thank you for your order!" appears and the cart is empty.
- **Actual:** The "Thank you for your order!" page does not open. The console shows "Da.cesetRart is not a function".
- **Screenshot:** error_user-TC06.png

![BUG-08: The order overview is still open after clicking Finish](images/ui/BUG-08.png)

### How to run the UI tests

Needs Node.js 20 or newer.

```
cd 1_UI_Testing/saucedemo-ui-tests
npm install
npm run setup
npm run test:saucedemo
npm run report
```
### Playwright report

![Playwright report: 11 passed, 7 failed](images/ui/playwright-report.png)
## 2. API testing

Eleven requests to https://restful-booker.herokuapp.com, sent with Postman: six main steps and five that try to break the API. Three bugs are reported below.

**Result: 5 of 11 requests returned the expected code.** All were sent to the live API with Postman on 16 December 2026. Of the 6 different codes, 3 are reported as bugs and 3 are explained in Notes 1 and 2. The bookings created were ID 1175 (requests 02 to 06) and ID 2422 (requests 09 to 11).

### Expected and actual results

Expected codes follow the training slides: 201 for a new record, 400 for bad input, 401 for not logged in. All data is made up.

| No. | Request | What is sent | Expected | Actual | Result |
|---|---|---|---|---|---|
| 01 | POST /auth | Correct username and password | 200 and a token | 200 and a token | Pass |
| 02 | POST /booking | Asha Tester, price 150, 10 to 12 January 2027 | 201 and a booking ID | 200 and a booking ID | Different code: Note 1 |
| 03 | GET /booking/ID | Nothing | 200, same data as sent | 200, same data as sent | Pass |
| 04 | PUT /booking/ID | First name changed to Meera, with token | 200, new name saved | 200, new name saved | Pass |
| 05 | DELETE /booking/ID | Token only | 200 | 201 | Different code: Note 2 |
| 06 | GET /booking/ID | Nothing, after the delete | 404 | 404 | Pass: the booking is gone |
| 07 | POST /auth | Wrong password | 401, no token | 200, "Bad credentials", no token | Fail: API-01 |
| 08 | POST /booking | No first name | 400 | 500 | Fail: API-02 |
| 09 | POST /booking | Ravi Tester, setup for request 10 | 201 and a booking ID | 200 and a booking ID | Different code: Note 1 |
| 10 | PUT /booking/ID | First name changed to Hacker, no token | 401 | 403 | Fail: API-03 |
| 11 | GET /booking/ID | Nothing, after request 10 | 200, name is still Ravi | 200, name is still Ravi | Pass |

**Note 1.** Create works, but the usual code for a new record is 201. The API's own documentation says 200, so this is a design weakness and not a broken feature.

**Note 2.** Delete works, but 201 means "Created", which is wrong for a delete. The documentation also says 201, so this is a design weakness too.

### Bug reports

All three are **API** bugs. Environment: https://restful-booker.herokuapp.com, Postman on Windows.

#### API-01: Login with a wrong password returns 200 OK

- **Found by:** request 07
- **Severity / priority:** Medium / High
- **Steps:** 1. Send POST /auth with username admin and password wrong_password. 2. Look at the status code.
- **Expected:** 401 Unauthorized and no token.
- **Actual:** 200 OK with the body {"reason": "Bad credentials"}. No token is given, so access is still blocked.
- **Why it matters:** An app that checks only the status code would treat the failed login as a success.
- **Screenshot:** request 07

![Postman: request 07 with a wrong password returns 200 OK and Bad credentials](images/api/request-07.png)

#### API-02: Creating a booking without a first name returns 500

- **Found by:** request 08
- **Severity / priority:** High / High
- **Steps:** 1. Send POST /booking with every field except firstname. 2. Look at the status code.
- **Expected:** 400 Bad Request with a message such as "firstname is required".
- **Actual:** 500 Internal Server Error. The response does not say which field is missing.
- **Why it matters:** The mistake is in the request, but the API reports a server failure. A 5xx code is always a bug.
- **Screenshot:** request 08

![Postman: request 08 without a first name returns 500 Internal Server Error](images/api/request-08.png)

#### API-03: Updating without a token returns 403 instead of 401

- **Found by:** request 10
- **Severity / priority:** Low / Low
- **Steps:** 1. Create a booking. 2. Send PUT /booking/ID with no Cookie header. 3. Look at the status code.
- **Expected:** 401 Unauthorized, because the user is not logged in.
- **Actual:** 403 Forbidden, which means logged in but not allowed. The booking is not changed, so the data is safe.
- **Why it matters:** The app cannot tell "please log in" from "you do not have permission".
- **Screenshot:** request 10

![Postman: request 10 without a token returns 403 Forbidden](images/api/request-10.png)

### All Postman screenshots

Requests 07, 08 and 10 are shown in the bug reports above. The other eight are below.

#### 01 Log in: 200 and a token

![Postman: request 01 returns 200 OK and a token](images/api/request-01.png)

#### 02 Create booking: 200, booking ID 1175

![Postman: request 02 returns 200 OK and booking ID 1175](images/api/request-02.png)

#### 03 Read booking: 200, same data as sent

![Postman: request 03 returns 200 OK with the booking for Asha Tester](images/api/request-03.png)

#### 04 Update booking: 200, name is now Meera

![Postman: request 04 returns 200 OK with the name Meera](images/api/request-04.png)

#### 05 Delete booking: 201

![Postman: request 05 returns 201 Created](images/api/request-05.png)

#### 06 Read deleted booking: 404

![Postman: request 06 returns 404 Not Found](images/api/request-06.png)

#### 09 Create a booking for test 10: 200, booking ID 2422

![Postman: request 09 returns 200 OK and booking ID 2422](images/api/request-09.png)

#### 11 Check the booking did not change: 200, name is still Ravi

![Postman: request 11 returns 200 OK with the name Ravi](images/api/request-11.png)

### How to run the API tests

Import `restful-booker.postman_collection.json` into Postman and send the
requests in order.

## 3. Backend testing

Four bookings were sent to https://restful-booker.herokuapp.com: one normal and three with data that makes no sense. Each was created and then read back to see what the server saved.

**Result: the server accepted all 4 bookings, but should have refused 3 of them.** All 8 requests were sent to the live server with Postman on 16 December 2026. The booking IDs were 12078, 12389, 12677 and 12973.

### Notes for the 4 bookings

| Booking | What I sent | What was saved | Should the server have accepted it? | Result |
|---|---|---|---|---|
| 1\. Normal | Asha Tester, price 150, 2027-01-10 to 2027-01-12 | The same | Yes, all the data is valid | Pass |
| 2\. Negative price | Meera Tester, price -100, 2027-01-10 to 2027-01-12 | Price -100 | No, a price cannot be below 0 | Fail: BACK-01 |
| 3\. Checkout before check-in | Ravi Tester, price 150, check-in 2027-01-20, checkout 2027-01-10 | The same wrong dates | No, a guest cannot leave before arriving | Fail: BACK-02 |
| 4\. Price is text | Kiran Tester, price "abc", 2027-01-10 to 2027-01-12 | Price null | No, a price must be a number | Fail: BACK-03 |

### Booking 1, field by field

| Field | Sent | Saved | Same? |
|---|---|---|---|
| First name | Asha | Asha | Yes |
| Last name | Tester | Tester | Yes |
| Price | 150 | 150 | Yes |
| Deposit paid | true | true | Yes |
| Check-in | 2027-01-10 | 2027-01-10 | Yes |
| Checkout | 2027-01-12 | 2027-01-12 | Yes |
| Additional needs | Breakfast | Breakfast | Yes |

Request 01, create:

![Postman: request 01 creates booking 12078 for Asha Tester and returns 200 OK](images/backend/request-01.png)

Request 02, read back:

![Postman: request 02 reads back the same data for Asha Tester](images/backend/request-02.png)

### Bug reports

All three are **Backend** bugs: a rule is missing on the server. Environment: https://restful-booker.herokuapp.com, Postman on Windows.

#### BACK-01: Server accepts a negative price

- **Found by:** Booking 2, requests 03 and 04
- **Severity / priority:** High / High
- **Steps:** 1. Send POST /booking with totalprice -100. 2. Note the booking ID. 3. Send GET /booking/ID.
- **Expected:** 400 Bad Request with a message such as "totalprice must be 0 or more". Nothing is saved.
- **Actual:** 200 OK. The booking is saved with the price -100.
- **Missing rule:** The price must be 0 or more.
- **Why it matters:** The hotel could owe the guest money, and sales totals would be wrong.

Request 03, create:

![Postman: request 03 sends price -100 and returns 200 OK with booking 12389](images/backend/request-03.png)

Request 04, read back:

![Postman: request 04 reads back the price -100](images/backend/request-04.png)

#### BACK-02: Server accepts checkout before check-in

- **Found by:** Booking 3, requests 05 and 06
- **Severity / priority:** High / High
- **Steps:** 1. Send POST /booking with checkin 2027-01-20 and checkout 2027-01-10. 2. Note the booking ID. 3. Send GET /booking/ID.
- **Expected:** 400 Bad Request with a message such as "checkout must be after checkin". Nothing is saved.
- **Actual:** 200 OK. The booking is saved with checkout 10 days before check-in.
- **Missing rule:** Checkout must be after check-in.
- **Why it matters:** The stay is minus 10 nights, so room availability and prices cannot be worked out.

Request 05, create:

![Postman: request 05 sends checkout before check-in and returns 200 OK with booking 12677](images/backend/request-05.png)

Request 06, read back:

![Postman: request 06 reads back check-in 2027-01-20 and checkout 2027-01-10](images/backend/request-06.png)

#### BACK-03: Server accepts text as a price and loses the value

- **Found by:** Booking 4, requests 07 and 08
- **Severity / priority:** High / High
- **Steps:** 1. Send POST /booking with totalprice "abc". 2. Note the booking ID. 3. Send GET /booking/ID.
- **Expected:** 400 Bad Request with a message such as "totalprice must be a number". Nothing is saved.
- **Actual:** 200 OK. Reading the booking back shows the price as null, not "abc", and no error is given.
- **Missing rule:** The price must be a number.
- **Why it matters:** The booking has no price, and the user is told that everything worked.

Request 07, create:

![Postman: request 07 sends price abc and returns 200 OK with price null](images/backend/request-07.png)

Request 08, read back:

![Postman: request 08 reads back the price as null](images/backend/request-08.png)

### How to run the backend tests

Import `restful-booker-backend.postman_collection.json` into Postman and send the
requests in order.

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

### Go test output

The output of `go test ./... -v` is long, so it is shown in parts.

#### Total: 47 passed, 3 failed

![Go test output. Total: 47 passed, 3 failed](images/go/01-totals.png)

#### Change password and list users: all passed

![Go test output. Change password and list users: all passed](images/go/02-change-password-list-users.png)

#### Login: all passed

![Go test output. Login: all passed](images/go/03-login.png)

#### Logout passed, and the 3 missing rules failed

![Go test output. Logout passed, and the 3 missing rules failed](images/go/04-logout-missing-rules.png)

#### Profile: all passed

![Go test output. Profile: all passed](images/go/05-profile.png)

#### Register: all passed

![Go test output. Register: all passed](images/go/06-register.png)

#### Permission middleware: all passed

![Go test output. Permission middleware: all passed](images/go/07-permission.png)

The `FAIL` line for the `handlers` folder is there because of the 3 missing rules.

To save all of the output in a text file, run this in PowerShell:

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
