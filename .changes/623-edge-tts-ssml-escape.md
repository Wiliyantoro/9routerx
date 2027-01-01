### Fixed

- Edge TTS now XML-escapes the text, voice, language and gender values inserted into the SSML request, preventing markup injection or malformed SSML.

### Verification

- `go test ./internal/handlers/media/ -run TestEdgeTTS -count=1`
- `TestEdgeTTSSSML_EscapesMarkup`
