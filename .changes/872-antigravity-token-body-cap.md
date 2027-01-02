## Fixed
- Cap the Antigravity token exchange response body at 1MiB like the sibling OAuth exchanges, so a huge upstream body cannot allocate unbounded memory.

## Verification
- `TestHandleAntigravityExchangeCapsTokenResponseBody` (oversized padded JSON returns 502 after the cap).
