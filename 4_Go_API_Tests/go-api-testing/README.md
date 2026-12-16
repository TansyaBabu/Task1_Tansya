# Go API testing

Each API is in its own file, with its test file next to it. Needs Go 1.24 or
newer. Nothing else has to be installed.

## Run the tests

```
go test ./... -v
```

| API | Code | Test |
| --- | --- | --- |
| `POST /register` | `handlers/register.go` | `register_test.go` |
| `POST /login` | `handlers/login.go` | `login_test.go` |
| `POST /logout` | `handlers/logout.go` | `logout_test.go` |
| `GET /profile` | `handlers/profile.go` | `profile_test.go` |
| `PUT /password` | `handlers/change_password.go` | `change_password_test.go` |
| `GET /admin/users` (admin only) | `handlers/list_users.go` | `list_users_test.go` |
| Login and role checks | `middleware/permission.go` | `permission_test.go` |

**3 tests fail, and that is expected.** `handlers/missing_rules_test.go` checks
rules that the API does not have yet:

| Test | Want | Got |
| --- | --- | --- |
| Register with a name of 1000 letters | 400 | 201 |
| New password is the same as the old one | 400 | 204 |
| 6th login after 5 wrong passwords | 429 | 401 |

One API only: `go test ./handlers -run TestLogin -v`

## Start the API (optional)

`go run .` starts it on http://localhost:8080. The admin is `admin@example.com`.
Its password is printed at the start, or set it with `ADMIN_PASSWORD`. Users are
kept in memory and are lost when the program stops.
