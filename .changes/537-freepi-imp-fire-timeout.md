## Fixed
- The FreePI launch handshake now bounds the `imp_url` GET with
  `freepiImpFireTimeout`, which was declared but never used. A hanging ad
  server could block the fire-and-forget handshake until the caller's context
  ended.

## Verification
- `TestFreepiHandshakeBoundsImpFire` (a never-answering imp endpoint is
  cancelled and the impression is still reported).
