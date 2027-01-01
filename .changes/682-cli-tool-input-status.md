### Fixed

- `POST /api/cli-tools/{tool}-settings` answers 400 when the adapter rejects the input: a missing model (`ErrModelRequired`) or a config structure the patcher refuses (`ErrUnsupportedStructure`). Other failures (I/O, permissions) stay 500, so the dashboard no longer reports a fixable field error as a gateway fault.

### Verification

- `go test ./internal/handlers/media -run TestCLIToolPostMapsInputErrorsToBadRequest -count=1` covers empty model (400), malformed TOML target (400), and an I/O failure (500).
- `go test ./internal/handlers/media -count=1` and `go vet ./internal/handlers/media/` pass.
