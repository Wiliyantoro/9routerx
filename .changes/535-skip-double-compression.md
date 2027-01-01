## Fixed
- The response-compression middleware no longer gzips a body the handler
  already encoded. Pre-compressed static assets (`Content-Encoding: br`/`gzip`
  from the embedded web handler) were gzipped a second time and relabelled
  `gzip`, corrupting them for browsers that accept both.

## Verification
- `TestResponseCompressionSkipsPreEncodedBody`
