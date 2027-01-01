# Redact userinfo from the legacy proxy egress label (PR 649)

### Fixed
- `internal/handlers/chat/egress.go`: the legacy per-connection proxy URL
  (`ConnectionProxyURL` or `providerSpecificData.connectionProxyUrl`) was carried
  verbatim into `Egress.Target`, and `Egress.LogValue` only collapsed newlines.
  A proxy of `http://user:pass@host:port` therefore printed its password on every
  usage row and in the `egress` log key, and again through `LogFailure` on a
  failed request. `Target` now goes through `redactProxyURL`, the one place proxy
  URLs are formatted for logs, so the label is `scheme://host:port`.

### Verification
- `internal/handlers/chat/egress_test.go`: table cases for credential-bearing
  URLs from both `ConnectionProxyURL` and `providerSpecificData`, asserting the
  label keeps `host:port` and drops userinfo; the existing credential-free cases
  are unchanged.
- `go test ./internal/handlers/chat -run 'TestResolveEgress|TestAssignedPool' -count=1` -> ok
- `go test ./internal/handlers/chat -count=1` -> ok (125.9s)
