## Fixed
- The Adapta web session cache is keyed by the whole client JWT instead of its
  first 32 bytes. Two tokens sharing a 32-byte prefix collided and reused each
  other's cached session token. The expanded key space is bounded to 256
  entries, evicting expired entries first and then the entry that expires
  soonest.

## Verification
- `TestAdaptaSessionJWTCacheKeysWholeToken` (fails on the truncated key),
  `TestAdaptaSessionJWTCacheIsBounded`,
  `TestAdaptaSessionJWTCacheEvictsExpiredBelowCapacity`.
