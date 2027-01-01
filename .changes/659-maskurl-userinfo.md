### Fixed

- `maskURLUserInfo` (`internal/handlers/dashboard/connections.go`) returned the raw string when `url.Parse` failed, so a malformed proxy URL (invalid port, bad escape, unbalanced bracket) still leaked its embedded password to the dashboard. The error path now strips the userinfo defensively; parsed URLs keep the `***` marker and the `u.User == nil` fast path.

### Verification

- `go test ./internal/handlers/dashboard/ -run TestMaskURLUserInfo -count=1` (new table test: malformed values contain neither username nor password)
- `go test ./internal/handlers/dashboard/ -count=1`
