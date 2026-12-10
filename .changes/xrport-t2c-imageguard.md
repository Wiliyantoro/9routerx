---
bump: patch
---

feat(executor): image magic-bytes guard

A helper that validates an image's real type from its magic bytes against an
allowlist before it is dispatched to a strict upstream. A file renamed .png but
carrying AVIF/TIFF/BMP/HEIC bytes is dropped with a clear error instead of being
forwarded to be rejected as "unsupported image" (the JetBrains/Cerebras 400 the
audit cites).

- guardImage(data, allowlist) returns the sniffed MIME and an error naming it
  when it is not allowed; the default allowlist is png/jpeg/gif/webp.
- http.DetectContentType decides, never the caller's extension.
- Tested with a real encoded PNG, a GIF, a BMP (rejected), empty, and a custom
  allowlist.

Re-encode of AVIF/HEIC needs a codec dependency, so v1 drops with an error; the
call-site wiring into the image lanes follows.
