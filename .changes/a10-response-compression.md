## Added
- Response compression negotiation (A10) via `9ROUTERX_RESPONSE_COMPRESSION=1`
  (default OFF). When the client sends `Accept-Encoding: gzip` and the response
  is not an event stream, eligible responses are gzipped.
- Event streams (`text/event-stream`) are NEVER compressed or buffered: the
  writer switches to passthrough the moment the handler sets that content type,
  and `Flush()` marks passthrough too, so streaming is never defeated by the
  buffer.

## Verification
- 5-way `TestResponseCompression` (gate off plain / gzip accepted compresses
  and round-trips / no Accept-Encoding plain / event-stream never compressed /
  small body plain) + `TestResponseCompressionStreamingPinsPassthrough` (chunked
  SSE passes through in order).
- go build, go vet, gofmt clean.
