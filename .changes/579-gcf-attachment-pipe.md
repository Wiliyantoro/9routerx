### Fixed

- GCF cell splitting now honors backslash escapes inside quoted cells, so JSON attachments containing escaped quotes and `|` no longer split into extra cells or fail to decode.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/compression/gcf -count=1` (Windows)
- CI on Linux
