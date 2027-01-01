### Fixed

- Video generation, edit and extension requests keep their subpath when a provider sets `VideoURL`, instead of all collapsing to the bare `VideoURL`.

### Verification

- `GOEXPERIMENT=jsonv2 go test ./internal/handlers/chat -run TestMultimodalPathKeepsVideoSubpath -count=1`
- `GOEXPERIMENT=jsonv2 go vet ./internal/handlers/chat`

