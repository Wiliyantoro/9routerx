# Changelog

## [v1.13.0] - 2026-12-24

## Fixed

- Sharing `~/.9router` with another application is now called out explicitly in the README (any tool, not only legacy 9Router): point 9RouterX at its own directory with `DATA_DIR` or open a specific file with `DB_PATH`; the `core schema: database schemaVersion ... is newer than this binary supports` refusal usually signals that path conflict rather than an old build, and the error message itself now hints at `DATA_DIR`/`DB_PATH`. The refusal logic and the default data path are unchanged.

## Added

- CI now ratchets gosec: the Lint job installs gosec pinned to `v2.31.0` and runs `scripts/gosec-ratchet.sh`, which compares the JSON report's issue count against `.gosec-baseline` (652 on the linux CI tree after the two justified `//#nosec` annotations) — a PR fails when the count grows, and dropping below the baseline prints a reminder to lower the pin in the same PR. The baseline file is one line with the regenerate command in a trailing comment.

## Fixed

- The two gosec INFO findings that were reviewed as safe now carry justified `//#nosec` annotations with no behaviour change: G115 on the per-request pool rotation counter in `internal/handlers/chat/pool_dispatch.go` (monotonic counter far below MaxInt64, consumed only modulo the pool count) and G201 on the pre-migration `VACUUM INTO` snapshot path in `internal/db/schema.go` (server-generated path, single quotes escaped, no user input). `gosec` no longer reports either finding.

## Added

- The svelte-check ratchet now pins a11y warnings as well as type errors: `web/scripts/svelte-check-baseline.json` carries `totalWarnings` (39 pre-existing findings, measured from the machine output), `svelte-check-ratchet.ts` parses ` WARNING ` lines alongside ` ERROR ` lines, fails when either count grows, and prints the deliberate `bun run ratchet:svelte -- --update` tightening path when a fix lowers the counts. A legacy baseline without `totalWarnings` is read as 0, and `--update` writes both counters. Error/fatal gating is unchanged.

## Added

- Provider footer strip now covers all three completion lanes — Chat Completions (`/v1/chat/completions`), Claude Messages (`/v1/messages`) and OpenAI Responses (`/v1/responses`) — for both non-stream and streaming responses. Non-stream responses remove a recognised provider footer from the answer before the 9RouterX footer is added; streaming responses strip per event with no new holdback, and a provider footer split across two deltas passes through unchanged (fail-open) on every lane. Patterns remain an allowlist, suffix-only, with no regex.

## Added

- Provider footer strip now works on the Responses lane (`/v1/responses`): non-stream responses strip a recognised provider footer from the last `output_text` part before the 9RouterX footer is appended; streaming responses strip each `response.output_text.delta` in place (frame count and `sequence_number` unchanged, `seqShift` untouched), and the full-text carriers (`response.output_text.done`, `content_part.done`, `output_item.done`, `response.completed`) strip the assembled provider footer before the 9RouterX footer is spliced so deltas and finished response agree. Fail-open on unparsable frames; the Chat Completions and Claude Messages lanes are untouched.

## Added

- Provider footer strip now works on the Claude Messages lane (`/v1/messages`): non-stream responses strip a recognised provider footer from the last text content block before the 9RouterX footer is added (no double footer when the block already ends with it), and streaming responses strip each `content_block_delta` / `text_delta` in place — unchanged frames stay byte-identical, no new holdback, and a provider footer split across two deltas passes through (fail-open). The `strip` flag is plumbed through to the Responses injector for the follow-up lane PR; the Chat Completions lane is untouched.

## Added

- Response watermark strip (`watermarkStripProviders`, default follows `watermarkEnabled`): a recognised upstream provider footer at the end of the answer is removed before the 9RouterX footer is injected on the Chat Completions lane (non-stream and stream), so the final answer ends with one watermark. Patterns are an allowlist (suffix-only, no regex; template `*Generated with ...*` plus documented TODO slots for verified provider footers — easy to extend). Streamed answers strip a footer only when it arrives as one whole delta: a footer split across deltas passes through unchanged (fail-open, backlog). The toggle lives in Settings → Response Watermark ("Strip provider footers"), and the new labels ship with id/zh translations.

## Added

- Streaming chat responses now strip a recognised provider footer per SSE event when `watermarkStripProviders` is on: each complete `data:` frame's `choices[0].delta.content` is decoded, stripped and re-encoded only when it changed, so the stream ends with the 9RouterX footer instead of stacking two watermarks. Empty-after-strip deltas are still sent with `content:""`, tool-call deltas stay byte-identical, no new holdback/pacing change is introduced, and a provider footer split across two deltas is not detected (fail-open, documented backlog).

## Added

- Non-stream chat responses now strip a recognised upstream provider footer from the end of `choices[0].message.content` before the 9RouterX footer is injected when `watermarkStripProviders` is on (default follows the watermark): the content ends with the 9RouterX footer only. Content without a recognised footer stays byte-identical, and a 9RouterX footer already present is not duplicated after a strip. The Claude Messages and Responses lanes are untouched.

## Added

- New setting `watermarkStripProviders` (default: follows `watermarkEnabled`; explicit value wins) wired through `SettingsData`/`parseSettings`, `GetWatermarkConfig` (now returns `enabled, text, strip`), the router adapter, and both `middleware.WatermarkConfig`/`config` snapshots (kept in sync for the `SetWatermarkSource` conversion). The dashboard settings key allowlist and the watermark cache invalidation cover the new key. Behaviour of the footer itself is unchanged until the strip path lands.

## Added

- Watermark footer strip matcher: an allowlist of provider footer signatures (`ProviderFooterPatterns`, template `*Generated with ...*` plus documented TODO slots for verified footers) and `stripProviderFooter`, which removes one recognised footer only from the end of `message.content` (suffix match, optional `---`/`\n\n---` separator, trailing whitespace tolerated; no regex, never matches mid-content). Wiring into the non-stream and stream paths follows in the next PRs.

## Fixed

- Provider-level pool round-robin now takes precedence over per-connection proxy bindings: with round-robin/random selected for a NoAuth provider every attempt rotates across the active pools, and a leftover per-connection `proxyPoolId` or `proxyPoolIds` list no longer locks the provider to one proxy.
- Dead proxies are replaced automatically in every mode: a pinned pool (or a rotation turn that lands on a dead pool) fails over to other active healthy pools within the same request, records the failed URL in the runtime blacklist, and keeps strict pools on the proxy path; a healthy pinned pool still serves its own members.
- A pool auto-deactivated by a failed probe is re-activated by a later passing probe (manual disables are never re-enabled by a probe).

## Verification

- `go test -count=1 ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/db/` — ok
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/chat/... ./internal/handlers/dashboard/... ./internal/db/...` — 0 issues
- New tests: `TestProviderRotationOverridesConnectionPoolPin`, `TestProviderRotationOverridesConnectionMultiPoolList`, `TestPinnedPoolClientFallsBackToAnotherActivePoolWhenDead`, `TestPinnedHealthyPoolStaysOnItsOwnPool`, `TestProviderRotationDeadTurnFailsOverToHealthyPool`, `TestProbeRecoveryReactivatesAutoDeactivatedPool`

## Fixed

- A single-URL proxy pool binding now records transport failures in the runtime blacklist (the old per-URL client never did), so provider pool rotation skips a dead egress on the next request instead of waiting for the health sweep; the pool client also resolves its proxy URL like an `*http.Transport` (`Proxy()`).
- Pools typed `socks5`/`https` no longer fall back to the plain client (direct egress) — every non-relay pool-backed binding uses the SSRF-guarded proxy transport.
- Provider pool rotation prefers pools with no recently failed member using an in-memory check instead of a `GetProxyPool` query per candidate per request.
- The dashboard NoAuth proxy card and the provider detail Apply-Proxy list count only active pools whose last probe did not fail.

## Verification

- `go test -count=1 ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/db/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/chat/...` — 0 issues
- `bun run check:svelte` 0 errors, `bunx oxlint --deny-warnings` 0, `bun run build` ok, `bun test src scripts` 1023 pass

## Fixed

- Deleting a proxy pool now names who pins it: the 409 body carries a `usedBy` block (connections with name + provider, provider strategies) and the message says what to unbind, and `GET /api/proxy-pools?includeUsage=true` exposes the same details; the dashboard shows the names instead of a bare count.
- Pool rotation is no longer treated as a pin: a pool that only rotation draws from can be deleted (rotation continues over the remaining pools), so failed pools are no longer blocked with an unexplained "still in use"; the multi-pool `proxyPoolIds` binding is now counted as a pin.
- Rotation skips pools whose last probe failed and member URLs that failed a live request in the last two minutes; pool dispatch and multi-member pool clients fail over to the next member/pool on connection errors (replayable bodies only), and provider rotation prefers pools with a fresh member.

## Verification

- `go test -count=1 ./internal/db/ ./internal/handlers/dashboard/` and the chat pool/failover tests
- `golangci-lint run --new-from-rev origin/main` — 0 issues
- `bun run check:svelte` 0 errors, `bunx oxlint --deny-warnings` 0, `bun run build` ok, `bun test src scripts` 1023 pass

## Fixed

- The four form modals (ApiKeyPolicyModal, EditConnectionModal, CreateComboModal, AutoPingScheduleModal) wrap their one-time prop seeds in `untrack`, so the state is captured on purpose and the Svelte `state_referenced_locally` warning is gone (34 → 0) instead of hiding a stale prop read. `svelte-check` warnings drop from 73 to 39 with 0 errors; oxlint 0, build ok, 1023 bun tests pass.

## Verification

- `bun run check:svelte` — 0 errors, 0 "captures the initial value" warnings
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun test src scripts` — 1023 tests, 0 fail

## Fixed

- `svelte-check` is at **0 errors** (was 34 after PR-1, 63 at the ratchet baseline): the App shell narrows settings before reading `displayCurrency`/`backgroundAnimation`, completes `pageMeta` for `media-video` and `keys`, drops the unused store import and dead helper; the icon badges take their tooltip from a wrapper span (IconProps has no `title`); the duplicate `ResolvedPickerExtras` import, the `isAutoFreeBusy`/`isAutoFamilyBusy` prop names, unused icon imports/props/state (CliToolsView, QuotaTable, TtsExampleCard, ProviderTopologyCard, App), the number/boolean `isActive` comparisons, the `stt`/`tts` capability comparisons in MediaProviderDetail (and its `key`→`apiKey` payload field), the `RecentRequestItem.tokens` read in AnalyticsView, the missing `SubmitEvent` argument wiring on AddCompatibleNodeModal, and the Tools catalog env-var typing are all fixed.
- `bun run ratchet:svelte` baseline tightened to 0.

## Verification

- `bun run check:svelte` — 0 errors (4644 files)
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun test src scripts` — 1023 tests, 0 fail

# perf(syncbundle): batch-load connections and webhooks once instead of per-item lookups

`importConnections` called `repo.GetProviderConnectionById(c.ID)` per connection
and `importWebhooks` called `repo.GetWebhookTarget(ctx, t.ID)` per webhook target,
so importing a bundle with N connections/webhooks issued N SELECT queries.

Both now batch-load once:
- `importConnections` calls `repo.ListProviderConnections(ctx, nil, false)` once
  and builds an in-memory map keyed by connection ID for O(1) lookups.
- `importWebhooks` calls `repo.ListWebhookTargets(ctx)` once and builds an
  in-memory map keyed by webhook target ID for O(1) lookups.

Per-item create/update calls remain unchanged — only the existence check is
batched, mirroring the pattern applied to `importCombos` in #442.

## Verification
- `go build ./internal/syncbundle/`
- `go test ./internal/syncbundle/ -count=1` — all pass

## Fixed

- `QuotaTrackerView` and the quota helpers share one `ProviderConnectionLike` shape with `ProviderConnection` (the index signature that rejected the real connection type is gone), `ConnectionUsageResponse` gains the `message` field the usage endpoint returns, and the freebuff session status union includes `queued` (emitted while a slot is provisioned). `svelte-check` drops from 61 to 34 errors with zero left in `QuotaTrackerView.svelte`, `FreebuffSessionBanner.svelte` and `ProviderDetailView.svelte`; the ratchet baseline is tightened to 34.
- Smaller type fixes in the same files: unused `lastUpdated` assignments, `isActive` comparison, `autoPingEditing.name` nullability, unused `parseModelIds`/`getIconPath`/`freebuffConnection`, optional `proxyUrl`, `ModelOption.name` and the freebuff `expiresAt` type.

## Verification

- `bun run check:svelte` — 34 errors (was 61), 0 in the three touched files
- `bunx oxlint --deny-warnings` — 0
- `bun run build` — ok
- `bun run ratchet:svelte` — baseline tightened to 34

## Fixed

- OAuth authcode client secrets come from the environment only (`GEMINI_CLI_OAUTH_CLIENT_SECRET`, `IFLOW_OAUTH_CLIENT_SECRET`); the built-in literals are removed so a missing env is visible instead of silently falling back (F1, hygiene).
- Per-key usage counters are flushed by a one-second background ticker (and the shutdown drain) instead of on the request path; the worst-case loss window is one interval (F2).
- `web/bun.lock` pins `devalue` 5.9.3 and `source-map-js` 1.2.2 (DY-01); `bun install --frozen-lockfile` passes.
- Pool member probes already close idle connections after each probe (`defer tr.CloseIdleConnections()`), which is the F6 recommendation.

## Verification

- `go test -count=1 ./internal/db/ ./internal/handlers/oauth/ ./internal/app/`
- `bun install --frozen-lockfile` (web) — 167 packages installed

## Fixed

- `CancelBatch` reports a sentinel error (`db.ErrBatchNotCancellable`) matched with `errors.Is` instead of comparing an error string (F5).
- Removed the unused `expandComboModels` wrapper (F3).
- `build.sh` no longer uses a one-item quoted `for` list (ShellCheck SC2066) (DY-04).
- `ARCHITECTURE.md` no longer states a stale release version — it points at `VERSION` (F-29).
- `.env.example` documents `ROUTER_MASTER_KEY`, `DB_PATH`, `TRUST_PROXY`, `TRUST_CLOUDFLARE` and `TRUSTED_PROXIES` (F-30).

## Verification

- `go test -count=1 ./internal/handlers/batches/ ./internal/db/ ./internal/handlers/chat/`
- `bash -n build.sh`

## Fixed

- The container image runs as a non-root user (`9routerx`, uid 10001) that owns `/data`; the three base images are pinned by digest, the binary is built with `-trimpath -buildvcs=false`, `THIRD_PARTY_LICENSES` ships inside the image, and the compose file publishes `127.0.0.1:20128:20128` with an explicit `HOST=0.0.0.0` (M-07/F18).
- Pi `models.json` is created in a 0700 directory, written 0600, and an existing loose file is tightened to 0600 (GS-04).
- Hermes `config.yaml` is written 0600 (tightening existing files), the default profile directory is 0700, and `.env` is tightened to 0600 (GS-05).
- Gemini debug dumps use `os.CreateTemp` with a random name and 0600 instead of fixed `/tmp` paths that could follow a planted symlink (GS-06).

## Verification

- `go test -count=1 ./internal/handlers/media/ ./internal/proxy/`
- `golangci-lint run --new-from-rev origin/main ./internal/handlers/media/... ./internal/proxy/...` — 0 issues
- New tests: `TestWritePiConfigTightensPermissions`, `TestWriteHermesConfigPermissions`, `TestWriteDebugDumpCreatesUniqueFiles`

## Fixed

- The update manifest no longer runs ahead of the release: `bump-version.sh` stops pre-bumping `version.json`, the release channel gate accepts a manifest at the previous stable release and rejects one ahead of the tag, the manifest step verifies every `downloadUrls` entry points at the tag before pushing, and the updater refuses a release-asset URL that does not point at `v<latestVersion>` (SC-02).
- Release workflows use least privilege: top-level `contents: read`, per-job permissions, `persist-credentials: false` with the token supplied only to the manifest push, and `environment: prod` on the binaries and npm publish jobs (SC-01, SC-09).
- Release binaries are built reproducibly (`BUILD_EPOCH` from the commit, `CGO_ENABLED=0 -trimpath -buildvcs=false`), attested with build provenance, and `SHA256SUMS.txt` is signed with minisign when `MINISIGN_PRIVATE_KEY` is configured (SC-03, M-08).
- npm publishing uses Node 22 with `id-token: write` and `--provenance` (SC-04).
- `THIRD_PARTY_LICENSES` (135 Go modules with their license texts) is generated by `scripts/gen-third-party-licenses.sh` and shipped with the release assets (SC-05).
- `.dockerignore` mirrors the secret-bearing `.gitignore` patterns with `**/` so local secrets never enter the builder layer (SC-06).
- The Homebrew formula is regenerated to v1.12.0 with the real release digests, `scripts/update-formula.sh` refreshes it, and the release fails when the Formula version or digests do not match `SHA256SUMS.txt` (SC-07, F9).

## Verification

- `go test -count=1 ./internal/updater/`
- `python -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"` (and npm-publish.yml)

## Fixed

- The five schema probes (`apiKeys` budget/per-key columns, `usageHistory` team/combo columns, `combos` budget) cache only a successful answer: a transient query error is no longer cached as "column absent" for the life of the process (CCE-05).
- Periodic budgets reserve in-flight requests atomically: the decision folds outstanding holds into the measured spend and holds one unit per armed axis until the request ends, so parallel requests can no longer all pass on the same ledger read (F-16).
- The SSE idle watch waits for its timer goroutine before cancelling and marks expiry only on a real idle deadline; a parent cancellation is reported as an error instead of a clean EOF (CCE-02).
- Worker goroutines (combo fusion, arena, jailbreak import, proxy-pool test, harvest probe, usage providers, usage writer jobs) recover panics and log them instead of crashing the gateway (CCE-06).
- The daily usage aggregate skips the update on a read failure other than "no row" and treats corrupt JSON as an error, so a transient failure no longer overwrites a day with one request (CCE-04).
- OAuth token refresh flights are bounded by a 60 s timeout and refresh clients by a 30 s timeout, so a stalled token endpoint cannot hold the refresh lock forever (CCE-03).
- `usageHistory` rows go through the non-droppable usage-writer path; failed attempts that consumed upstream tokens are recorded with status `error`, cost 0 and no client attribution (F-17, F-18).
- Settings integers and retry/concurrency limits are clamped to the int32 range before atomic stores/comparisons (L-09).

## Verification

- `go test -count=1 ./internal/db/ ./internal/budget/ ./internal/handlerutil/ ./internal/proxy/... ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/middleware/`
- `golangci-lint run --new-from-rev origin/main` — 0 issues
- New tests: `TestSchemaProbeRetriesAfterError`, `TestSchemaProbeCachesFalseAfterSuccess`, `TestReserveConcurrentAdmitsExactlyBudget`, `TestReserveRefusesAtCeilingAndReportsMeasuredSpend`, `TestIdleWatchScanSuccessDoesNotMarkExpired`, `TestIdleWatchParentCancelReportsError`, `TestIdleWatchIdleTimeoutEndsCleanly`, `TestRecoverWorkerRecoversPanic`, `TestDedupRefreshTimesOut`, `TestRefreshHTTPClientBoundsTimeout`; updated `TestParseDailyDataPure` and `TestLogFailure_DifferentiatesCanceledFromError`

## Fixed

- Cursor protobuf parsing no longer panics on malformed frames: the length-delimited boundary is checked against the bytes remaining after the length varint (uint64, before any int conversion) and varints over 64 bits / truncated varints are rejected — the 4-byte PoC `{0x0A,0x03,'a','b'}` now decodes to no field (GS-01).
- Cursor gzip/zlib/raw-deflate decompression, the frame decoder and the session trailer gunzip are capped (`ROUTER_CURSOR_MAX_FRAME`, default 16 MiB, clamped 1–64 MiB; 1 MiB for the session trailer); oversize frames are dropped and counted, the pending frame buffer and the whole Cursor stream are bounded, and `google.protobuf.Value` recursion is depth-limited (GS-02, GS-03, EX-01, EX-02).
- All scanner-lane upstreams and the shared SSE scanner read through a total-stream `io.LimitReader` (`MaxUpstreamBodyBytes`); the opencode bridge pending line buffer is capped (EX-02).
- Windsurf usage varints are capped at int32 before conversion, and the Meta protobuf parser checks byte lengths in uint64 against the remaining buffer (GS-07, GS-08).
- Self-update fsyncs the verified binary and directory, uses a single atomic rename with a hardlink `.old` fallback on POSIX, health-gates a restart when a `.old` fallback exists (restoring it if `/health` does not answer within 30 s), validates `Content-Range` on resumed downloads, refuses non-newer target versions unless `ROUTER_ALLOW_UPDATE_DOWNGRADE=1`, and clamps `AUTO_UPDATE_INTERVAL_HOURS` to 1–720 (F-09, F-10).

## Verification

- `go test -count=1 ./internal/proxy/... ./internal/updater/...`
- `golangci-lint run --new-from-rev origin/main ./internal/proxy/... ./internal/updater/...` — 0 issues
- New tests: `TestPbDecodeTruncatedLengthDoesNotPanic`, `TestPbReadVarintRejectsOverlong`, `TestCursorDecompressBombCapped`, `TestCursorDecodeFramesRejectsOversizeLength`, `TestCursorFramePumpDropsOversizePending`, `TestCursorDecodeAgentValueDepthCap`, `FuzzCursorPbDecode`, `TestGunzipSessionTrailerCapped`, `TestWindsurfUsageTokensCapped`, `TestProtoParseFieldsHugeLengthNoPanic`, `TestContentRangeMatches`, `TestPerformSelfUpdateRefusesDowngrade`, `TestRestoreOldBinary`, `TestWaitForReplacementHealthTimesOut`, `TestResumeRangeMismatchTruncatesPart`

## Fixed

- JSON import now validates the payload before any table is wiped: empty payloads, foreign formats, newer export versions and payloads with no recognised section are refused with 400; a payload without a `settings` section keeps the live settings row; malformed limit values (negative/fractional/string) are rejected instead of coercing to unlimited; the response reports accepted/skipped/duplicate counts per section and a pre-import `VACUUM INTO` snapshot path (F-04, F-07).
- The JSON export is marked as a config export (`format: 9routerx-export`, `version: 1`, `kind: config-export`, `excluded: [...]`) and no longer carries the TOTP enrollment or the tunnel/Cloudflare/Tailscale credentials; a restore keeps the live values of those keys (F-06, M-03; documented in `docs/CONFIG_EXPORT.md`).
- SQLite restore now maps columns by name (live∩backup intersection), runs `PRAGMA integrity_check` on the backup first, takes a `pre-restore-*.sqlite` snapshot, and reports skipped/live-only tables and columns; a table with no columns in common fails with a report naming both lists (F-05).
- Auto-backup names include a nanosecond + sequence suffix (same-second backups no longer collide), `AutoBackupStatus` separates `lastAttemptAt`/`lastSuccessAt` with retry on the next tick after a failure, a JSON exporter failure is recorded as `partial`, and `intervalHours < 1` is refused (F-08).
- Schema bootstrap refuses a database stamped with a newer `schemaVersion`, takes a `pre-migrate-*.sqlite` snapshot before schema-changing bootstraps, runs the whole bootstrap in one `BEGIN IMMEDIATE` transaction, restores UNIQUE/PRIMARY KEY guarantees on columns added to existing tables via a unique index, and wraps the legacy provider-id migration in a transaction (F-01, F-02, F-03).

## Verification

- `go test -count=1 ./internal/handlers/... ./internal/app/ ./internal/backup/ ./internal/db/ ./internal/middleware/ ./internal/auth/`
- `golangci-lint run --new-from-rev origin/main ./internal/db/... ./internal/backup/... ./internal/handlers/dashboard/...` — 0 issues
- New tests: `TestImportRejectsEmptyAndUnknownPayload`, `TestImportKeepsLiveSettingsWhenPayloadHasNoSettings`, `TestImportRejectsMalformedLimits`, `TestImportReportCountsSkippedAndDuplicates`, `TestExportStripsTOTPAndTunnelSecretsAndCarriesMarker`, `TestPreImportSnapshotCreatesFile`, `TestRestoreFromSQLiteBackupMapsColumnsByName`, `TestRestoreFromSQLiteBackupRejectsNoCommonColumns`, `TestRestoreFromSQLiteBackupRejectsCorruptFile`, `TestEnsureCoreSchemaRejectsNewerSchemaVersion`, `TestAddColumnIfMissingRestoresUniqueConstraint`, `TestEnsureCoreSchemaSnapshotsBeforeMigration`, `TestEnsureCoreSchemaConcurrentBootstrap`, `TestCreateBackupUniqueNamesSameSecond`, `TestCreateBackupJSONFailureIsPartial`, `TestTickRetriesAfterFailedAttempt`, `TestSetAutoBackupConfigRejectsIntervalBelowOneHour`

## Fixed

- The dashboard login routes (`/api/auth/login`, `/api/auth/login/totp`, including the `/v1/api/...` alias) now reject a `Host` header that is not an IP literal, `localhost` / `*.localhost`, the configured listen hostname, or a configured tunnel / Tailscale hostname — closing the DNS-rebinding path that reached the fresh-install default-password guard from loopback (H-04, AZ-10).
- The backup export gate no longer trusts `requireLogin=false`: the database download always needs a dashboard session, the local CLI token or a verified password step-up, so a dummy `x-9r-password` header on a login-off install answers 401 instead of handing out the database (M-02).
- Session cookie `Secure` is now set on direct TLS (`r.TLS != nil`) and on `X-Forwarded-Proto: https` only when the socket peer is a loopback or trusted proxy; `ClearCookie` carries the same `Secure` attribute as `SetCookie` (L-02).

## Verification

- `go test -count=1 ./internal/auth/ ./internal/middleware/ ./internal/handlers/...`
- `golangci-lint run --new-from-rev origin/main ./internal/auth/... ./internal/handlers/... ./internal/middleware/...` — 0 issues
- New tests: `TestLoginRejectsUntrustedHost`, `TestLoginAllowsConfiguredTunnelHost`, `TestExportDatabase_RequireLoginFalseStillNeedsCredential`, `TestSecureCookieRules`, `TestClearCookieMirrorsSecure`

## Fixed

- Dashboard access-token scope now enforces an explicit allowlist instead of a path denylist: TOTP enroll/verify/disable, tunnel/Tailscale control, vault rotation, settings history and rollback, CLI-tool config writes, OAuth import/auto-import, jailbreak import, proxy-pool deploy, dashboard fetch/proxy surfaces and log deletion require the admin scope (H-01, H-02, H-03, M-01, M-05, AZ-01..AZ-05, AZ-08).
- Scoped tokens can no longer read secret-bearing responses (`/api/settings`, `/api/tunnel/status`, `/api/settings/history`, provider header overrides, stored request details, console/audit/security logs, session memories, usage export), and PUT/PATCH `/api/settings` accepts only an allowlisted set of operator settings for non-admin tokens — including the password-change path (AZ-02, AZ-05, AZ-09).
- Side-effecting GETs (OAuth authorize/poll-status, notifications scan, provider model lists, TTS voices, usage per-connection, doctor, update check, headroom proxy) are refused to the read scope and CSRF-checked for cookie sessions (AZ-06).
- Settings history masks TOTP and tunnel/Cloudflare/Tailscale secrets and refuses rollback of those keys (H-03, AZ-03).
- Headroom proxy strips every `x-9r-*` gateway credential header before forwarding (AZ-07).
- The generic CLI-tool settings loop skips `hermes` so the per-profile handler is no longer shadowed (AZ-08).
- The SSRF guard blocks the Azure WireServer metadata address by IP range, and the proxy allowlist now matches host:port only (M-05).

## Verification

- `go test -count=1 ./internal/handlers/... ./internal/proxy/ ./internal/middleware/ ./internal/db/ ./internal/netguard/`
- `golangci-lint run --new-from-rev origin/main ./internal/middleware/... ./internal/handlers/... ./internal/db/... ./internal/netguard/... ./internal/proxy/...` — 0 issues
- New tests: `TestAccessTokenScopeMatrixSensitiveRoutes`, `TestSensitiveRoutesRequireAdminScope`, `TestRequireDashboardAuthChecksOriginOnSideEffectGETs`, `TestUpdateSettings_ScopedTokenAllowlistAndPasswordPath`, `TestSettingsHistoryMasksTOTPAndTunnelSecrets`, `TestHeadroomProxyStripsGatewayCredentialHeaders`, `TestCLIToolLoopSkipsExplicitHandlers`

## Added

- **Combos** header now carries the additive generators that previously existed only as endpoints: **Auto Free** (`POST /api/combos/auto-free`, rebuilds the free-tier combo from connected free models), **Auto Family** (`POST /api/combos/auto-family`, one fallback combo per usable model family) and **Import Presets** (new dialog over `GET/POST /api/combos/presets` for the Claude and Cursor preset sets, with an exists/new preview and "create missing").
- **Plans** table gains an **Apply plan to API keys** action (new dialog over `POST /api/plans/{id}/apply-keys`): pick keys from the live key list, select all, apply in one transaction and see the applied count.
- **Providers** overview gains a **Sync catalog** button (`POST /api/models/catalog-sync` from `GET /api/models/catalog-sync`) that refreshes the models.dev model catalog and reports the resulting model count.
- **Pi CLI settings** card in CLI Tools (the Pi tool detail now renders it, like the Hermes card): reads `GET /api/cli-tools/pi-settings` (installed, config path, saved block), saves base URL / API key / default model through `POST` (writes the `9router` provider block into `models.json`) and removes the block through `DELETE`.

## Verification

- Web: `bun run build` ok; `bunx oxlint --deny-warnings` ok; `bun test src scripts` 1023 pass / 0 fail; `bun run ratchet:svelte` 61 errors (baseline 63).

## Added

- Settings now exposes the operator settings that previously existed only in the settings blob: a **Routing Behavior & Admission** card (`providerMaxConcurrency`, `providerMaxQueue`, `quotaWaitEnabled`/`quotaWaitMaxSeconds`, `contextWindowFallbackEnabled`, `weightedCredentialScheduling`, `comboStickyRoundRobinLimit`, `seatAttemptBudgetMs`) and an **Integrations & Safety** card (`reversibleCompaction`, `statuslineEnabled`, `allowPrivateProviderURLs`, Uptime Kuma heartbeat + push URL + interval, `autoUpdate`, `updateCheckEnabled`, and the global `hiddenModels` list edited one pattern per line). The Edit Connection modal gains **Schedule Weight** (0 excludes a connection from rotation, blank = equal weight) and the provider overrides modal gains **Seat budget (ms)**.

## Fixed

- The Uptime Kuma heartbeat settings were never parsed into `SettingsData` (`applyUptimeKumaSettings` was missing), so a stored `uptimeKumaEnabled`/`uptimeKumaPushUrl` could never switch the heartbeat on; they are parsed now.
- Saving provider header overrides no longer wipes the provider's seat budget: `SetProviderOverride` patched the whole provider entry (headers-only saves dropped `seatBudgetMs`), and `GET`/`PUT /api/providers/{id}/overrides` now carry and accept `seatBudgetMs` (an omitted field keeps the stored value; negative values are refused).
- `PUT /api/connections/{id}` accepts `scheduleWeight` (non-negative integer; `null` clears it; negative/fractional/non-numeric refused) and `GET /api/connections` lists it back.
- Removed the phantom **Outbound Proxy** entry from the command palette and the unused `outboundProxy*` fields from the frontend `Settings` type — no backend setting or Settings section ever existed for them.
- The new numeric settings are validated as numbers at the settings boundary (`numericSettingKeys`).

## Verification

- `go test -run 'TestHandleUpdateSettings_UIGapSettingsRoundTrip|TestProviderOverridesSeatBudgetSurvivesHeaderSaves|TestHandleUpdateConnection_ScheduleWeight' ./internal/handlers/dashboard/`
- `go test ./internal/handlers/dashboard/ ./internal/db/`
- Web: `bun run build`; `bunx oxlint --deny-warnings`; `bun test src scripts` (1023 pass, incl. `hiddenModels.test.ts`); `bun run ratchet:svelte` (60 errors, baseline 63).

## Added

- Settings → **Response Watermark** card: the watermark footer settings (`watermarkText`, `watermarkEnabled`) now have a UI — a toggle plus the footer text field, hydrated from `GET /api/settings` and saved with the rest of the settings; the save path invalidates the middleware cache so a new text lands on the next request.

- The shipped watermark footer default is now the three-line community footer (`Support & Join our community :` / `9RouterX - https://yanstd888.github.io/9routerx/` / `Telegram - https://t.me/aiclub_id`) in the middleware constant, `DefaultSettings`, the `GetWatermarkConfig` fallback and the Settings card default/placeholder; the footer field is a textarea so the multi-line text edits as typed. Installs that already stored their own `watermarkText` keep it until edited in Settings.

## Fixed

- The response watermark footer now covers the **Claude Messages** (`/v1/messages`) and **OpenAI Responses** (`/v1/responses`) lanes in addition to Chat Completions, streaming and non-streaming. Claude non-stream appends the footer to the last text content block and Claude streaming injects one extra text content block (start/delta/stop at the next free index) right before `message_delta`/`message_stop`; Responses non-stream appends to the last `output_text` part and Responses streaming injects one `response.output_text.delta` right before `response.output_text.done` and patches every full-text carrier after it (`output_text.done`, `content_part.done`, `output_item.done`, `response.completed`/`response.incomplete`) to the same text, shifting `sequence_number` on native streams so the numbering stays strictly increasing. Tool-call-only and reasoning-only turns stay untouched on every lane.

## Verification

- `go test ./internal/middleware/ -run TestWatermark` — Claude non-stream last text block / tool-only untouched; Claude stream footer block before `message_delta` / tool-only untouched / frames split across writes; Responses non-stream `output_text` / no-text untouched; Responses stream injected delta + done/content_part.done/output_item.done/completed patched / `sequence_number` shift / no-text untouched; sibling routes (`messages/count_tokens`, `responses/compact`, `embeddings`, `models`) untouched.
- `TestHandleUpdateSettings_WatermarkRoundTrip` — the Settings card's save payload lands in `GetWatermarkConfig()` and `GET /api/settings` returns both fields; toggling off keeps the text.
- `go test ./internal/middleware/ ./internal/handlers/...`; `go vet ./internal/middleware/...`; `go build ./...`; `golangci-lint run --new-from-rev origin/main` 0 issues.
- Web: `bun run build`, `bunx oxlint --deny-warnings`, `bun test src scripts` (1017 pass), `bun run ratchet:svelte` (60 errors, baseline 63).

## [v1.12.0] - 2026-12-23

## Fixed

- Proxy pool health check (`POST /api/proxy-pools/{id}/test` — the "Test All" / "Health Check" actions) now probes every usable member URL of the pool instead of one sampled entry: the pool passes while at least one member answers (latency = fastest alive member), fails only when every member fails, and the response carries `alive`/`total`. A failed check persists `lastError` with `latency: 0` and deactivates the pool; a passing check never writes `isActive`, so a relay probe no longer re-enables a pool the operator disabled, and an aborted request (closed tab) persists nothing.
- "Delete Failed" now removes failed pools reliably: a dead pool leaves rotation on the failed check, legacy failed-but-active rows are parked before deletion, the after-check prompt offers deleting the dead pools, and the 409 / bulk notices say "still in use" instead of presenting rotation or strategy bindings as bound connections.
- Smaller fixes on the same feature: `socks5://` and `socks5h://` pool URLs can be created and updated (the validator rejected them while the pool type and the transport supported them), a failed pool-list load shows a retry banner instead of the "No proxy pool entries yet" empty state, batch import dedupes on the normalised proxy URL (a pool with `noProxy` set was re-imported as a duplicate; multi-URL members count as taken), and concurrent pool writes can no longer drop each other's data-blob keys.

## Verification

- `go test ./internal/handlers/dashboard/ -run 'TestProxyPool|TestDeleteFailedPool|TestHandleTestProxyPool|TestTestRelayPool'` — failure deactivates + stores the error with latency 0; pass leaves the enabled state untouched for HTTP and relay pools; every usable member URL is probed (mixed pool 1/2 alive passes, all-dead fails with "all 2 proxies failed"); socks5/socks5h accepted and ftp rejected; a failed pool deletes with 200 after the check while a live rotating pool still answers 409.

## Changed

- Telegram release notifications now list the release's real entries instead of bare category headings: each bullet is folded onto one line and prefixed with its section (`[Fixed]`, `[Added]`, `[Performance]`, …), `Verification`/`Notes` blocks and plain paragraphs are skipped, a fragment's own title heading counts as an entry, each entry is clipped at 240 characters and at most 12 are listed (with `… and N more in the release notes`); a self-test (`scripts/notify-telegram-test.sh`) runs in the Lint CI job.

## Verification

- `bash scripts/notify-telegram-test.sh` (format, truncation, verification-skip, release-boundary, 4096-char and prerelease-banner checks) and `notify-telegram.sh --dry-run` against the published v1.11.0 notes and the v1.12.0 changelog preview.

## Fixed

- `GET /api/keys` now returns each key's `planId` (#443), so the Edit key & policy modal shows the assigned plan instead of "default" and a Save no longer posts `planId: ""` and silently detaches the key from its plan and budget.

## Verification

- `go test ./internal/handlers/dashboard/ -run TestApiKeyListingCarriesPlanID` — assigns a plan, asserts the listing carries `planId` (and `""` for an unplanned key), then replays the modal's Save payload and asserts the assignment survives.

# perf(syncbundle): batch-load combos once instead of per-entry GetComboById

`importCombos` called `repo.GetComboById(c.ID)` for every combo in the bundle,
so importing a bundle with N combos issued N SELECTs. It now calls
`repo.GetCombos()` once and builds an in-memory map, making each lookup O(1)
and the whole import a single query.

## Verification
- `go build ./...`
- `go test ./internal/syncbundle/ -count=1`

## Fixed

- `kilo-gateway` now carries the `NoAuth` registry flag, so the dashboard renders it as a keyless provider card with the proxy-pool selector (the opencode experience) instead of a Free Tier card with an API-key field; the runtime `KnownProviders` flags stay `AuthOptional` + `NoAuth: false`, so a user-supplied key is still sent for the paid tiers.

## Verification

- `go test ./internal/providers/ -run TestKiloGateway -count=1` (`TestKiloGatewayAuthOptional`, `TestKiloGatewayFreeCatalogSnapshot`)

### Performance

- The per-request settings reads — the guardrail kill-switch (`GetGuardrailsEnabled`) and the global rate-limit fallback (`GetRateLimitDefaults`) — are cached against a settings generation counter that every settings write bumps, so the chat hot path pays an atomic load instead of a settings SELECT plus JSON parse; writers that touch the row outside the normal path (backup restore, provider-node rename) invalidate it immediately, with a 5 s TTL as a backstop.

### Performance

- Outbound guardrail policy resolution is cached per (repo, API key, model) target instead of running the three per-scope `guardrail_policies` SELECTs on every chat request: the answer (including "no policy") is reused for up to 5 s and dropped immediately when a policy write bumps the repo's new policy generation (`Create/Update/DeleteGuardrailPolicy`).

### Performance

- Per-key usage counters (`usedCount` / `lastUsedAt`) are now batched: authenticated requests aggregate in memory and one `UPDATE` per key lands per second instead of one SQLite write per request on the auth hot path. The dashboard key list and graceful shutdown drain the pending increments, so the displayed counts stay current and the last second of traffic is not lost.

### Added

- Per-account provider admission bounds are now operator settings: `providerMaxConcurrency` (in-flight cap per provider account, default 16 — previously a fixed 3) and `providerMaxQueue` (requests allowed to wait for a slot before the gate answers 503, default 128 — previously 20). Changes reach the live controller on the next request and on settings-history rollback without a restart, so a burst queues instead of failing with `account concurrency limit`.

## Added

- API-key `/v1/chat/completions` responses now carry an operator-configurable footer line (`watermarkText`, default `9RouterX - https://yanstd888.github.io/9routerx/`; `watermarkEnabled`, default on) appended to non-streaming content and as one delta chunk before `data: [DONE]` when streaming; live-updatable via `/api/settings` without restart.

### Performance

- API-key authentication no longer re-runs the argon2id verifier (~80 ms, 64 MiB per call) on auth-cache hits: the DB lookup and verify now run only on a cache miss, while the per-request active/expiry checks and dashboard invalidation stay unchanged.

## Fixed
- README and the Docker Hub mirror notes now name the real Docker Hub repository `yanstd88/9routerx` instead of `yanstd888/9routerx`; the mirror has always pushed to the account in `DOCKERHUB_USERNAME`, and GHCR (`ghcr.io/yanstd888/9routerx`) stays canonical.

## Verification
- Docker Hub API: `yanstd88/9routerx` lists tags `latest`, `1.11`, `1.11.0` (2026-12-22T13:12Z); `yanstd888/9routerx` returns 404.
- Release run `51065360723` mirrors `docker.io/***/9routerx:{latest,1.11,1.11.0}` from the matching GHCR manifest.

# perf(chat): batch-load combos and aliases once per flatten expansion

`expandComboModels` and `flattenComboModels` called `GetComboByName` and
`GetModelAlias` per name per level, so a combo with N members and a nested
depth D cost N×D+1 SELECTs. They now load every combo and every model alias
into in-memory maps once, so the same expansion costs 2 SELECTs instead of
O(N×D). The old per-name reads remain as a fallback when the batch load fails,
so behaviour is identical to the old code.

## [v1.11.0] - 2026-12-22

## Fixed

- Kilo Gateway registry entry required an API key even though the upstream
  gateway accepts anonymous requests (200 req/hour per IP, no account —
  verified live). Auth is now optional: anonymous requests omit the
  Authorization header, supplied keys are still sent.
- Refreshed the kilo-gateway free-model catalogue to the live snapshot of
  22 Dec 2026: 15 active free ids (11 new, including upstage/solar-mini-4-5-free,
  recursive/flint-v1.1:free, scaledown/toolcall:free), and 8 stale ids moved to
  the discontinued regime (tencent/hy3:free, stepfun/step-3.7-flash:free,
  poolside laguna pair, cohere/north-mini-code:free, nvidia/nemotron-3-super-120b-a12b:free,
  nvidia/nemotron-3.5-content-safety:free, kwaipilot/kat-coder-pro-v2.5:free).
- Synced the static discovery list (ProviderModels kgw/kilo-gateway) with the
  same snapshot; paid auto tiers (frontier, balanced) stay listed for BYO-key
  connections and keep answering 401 PAID_MODEL_AUTH_REQUIRED without one.

## Verification

- go build ./...
- go test -count=1 ./internal/providers/ ./internal/proxy/...
- Live probe without Authorization: POST api.kilo.ai/api/gateway/chat/completions
  returns 200 for kilo-auto/free and nvidia/nemotron-3.5-super-vl:free.

## Changed
- Cleared the production lint debt: `golangci-lint run ./...` reports 0 issues (997 uncapped before) across errorlint, ineffassign, gofmt, unused, rowserrcheck, sqlclosecheck, errcheck, noctx and staticcheck. The three bodyclose false positives on the `bodyCloser` indirection carry a `//nolint:bodyclose` with reason.
- ST1005 lowercase sweep of error strings (two test expectations updated), `internal/proxy/aws` `RefreshLeadMS` renamed `RefreshLead`, and the seven leftover per-package `attribution.go` fragments (unused since the deadcode sweep) removed.

## Verification
- `golangci-lint run ./...` → 0 issues; `golangci-lint run --new-from-rev=origin/main ./...` → 0 issues.
- `go test -count=1 ./...` exit 0; `go vet ./...`, `go vet -tags=integration ./...`, and linux/darwin cross-builds exit 0.

## Removed
- Removed 80 unreachable functions across 53 files (844 deletions) reported by `deadcode -test ./...`, including unused backup scheduler wrappers, observ package-level wrappers, Windows handoff stubs, unused Bedrock decode helpers, unused SSE heartbeat constructors, duplicate attribution canaries, and unused test helpers.
- Kept the 6 protected entries (`StatusWriter.WriteHeader`, `daemonPID`, `portFromConfig`, `readPointer`, `sameExe`, `alive`) and `ResetLoopForTest`, which is used by the integration-tagged `internal/integration/modelhealth_operator_test.go`.

## Verification
- `deadcode -test ./...`: 87 entries before, 7 after (6 protected + `ResetLoopForTest`).
- `go build ./...`, `go vet ./...`, and `go test -count=1 ./...` exit 0.
- `GOOS=linux` and `GOOS=darwin` `go build ./...` exit 0; `go vet -tags=integration ./...` exit 0.
- `golangci-lint run --new-from-rev origin/main ./...` reports 0 issues.

## Fixed
- Registered the four TOTP dashboard endpoints that already had complete handlers: `GET /api/totp/status`, `POST /api/totp/enroll/start`, `POST /api/totp/enroll/verify`, `POST /api/totp/disable` (production table and the tests-only mirror). They stay outside the admin-only set because each user manages their own factor.

## Verification
- `go vet ./...` exit 0; `go test -count=1 ./internal/handlers/ ./internal/handlers/dashboard/` both pass.
- Red-first `TestTOTPRouteWiringShape` and `TestSetupServerRouter_TOTPRoutesAreLive` guard the wiring.

## Fixed
- The SSO buttons on `/login` no longer redirect to `/api/auth/oidc/start` or `/api/auth/saml/start`, which are not registered in this build. They now show "SSO login is not supported in this build" (translated in the `id` and `zh` locales).

## Verification
- `npm run build` passes.
- `npm run check:svelte` reports the same 60 pre-existing errors / 70 warnings as `origin/main`; none come from `LoginView.svelte`.

## Changed
- Documented the `rsa.EncryptPKCS1v15` deprecation (SA1019) in `internal/proxy/executor/qoder.go` with a reasoned `//nolint:staticcheck` plus `//lint:ignore SA1019`, because the qoder upstream client protocol is locked to PKCS#1 v1.5. No crypto algorithm changed.

## Verification
- `go build ./...` and `go test -count=1 ./internal/proxy/executor/` pass.
- `golangci-lint run --new-from-rev origin/main ./internal/proxy/executor/...` reports 0 issues; standalone staticcheck no longer reports qoder.go.

## Fixed
- Creating or updating a connection now rejects a private, loopback or cloud-metadata `baseUrl` before it is stored, using the same rule as the probe path. Operator opt-ins for private networking still apply.

## Verification
- `TestCreateConnectionRejectsLoopbackBaseURL` and `TestUpdateConnectionRejectsLoopbackBaseURL` assert 400 and that no row was stored or changed; the create test goes red when the guard is removed.

## Fixed
- `/api/metrics` now exports `routerx_uptime_seconds` and `routerx_build_info{version=...}` from process start, instead of an empty body before the first forwarded request.

## Notes
- Prometheus metric names must start with a letter or underscore, so the requested `9routerx_*` prefix is not usable; `routerx_*` is used instead of the client's silent `_routerx_*` rewrite.

## Changed
- Bump `github.com/go-chi/chi/v5` from v5.4.0 to v5.5.0, closing the package-level govulncheck finding GO-2026-6824. No other dependency changed.

## Verification
- `go build ./...`, `go test -count=1 ./internal/db/ ./internal/handlers/chat/`, and `govulncheck ./...` (no vulnerabilities found).

## Added
- Antigravity catalog now lists the Gemini 4 Hydrogen, Carbon and Neon families plus Gemini Helium, so they can be selected in a combo. The bare family id maps to the high tier and `gemini-4-helium` resolves to `gemini-helium-high` (#417).

## Verification
- `go test -count=1 ./...` (including `TestAntigravityCatalogIncludesGemini4Families` and the Antigravity wire-id invariants), `golangci-lint run --new-from-rev origin/main`, and `cd web && npm run build`.

## Added

- Demo GIF (`docs/demo/9routerx.gif`, 960x540, 10 fps, 36.3 s, 2.9 MB) and MP4 (`docs/demo/9routerx.mp4`, 1280x720) embedded in the README after the "What is 9RouterX?" paragraph.

## Verification

- `go test ./tools/sitegen/...` passes; `go run ./tools/sitegen -out _site` copies `_site/docs/demo/9routerx.gif` and keeps the README image path.
- Frames come from real `9routerx version` / `9routerx status` output and the screenshots in `docs/screenshots/`; no API keys appear.

## Added

- IndexNow notification after each site deploy: the public key file `site/e4ea216d1f3f5f6f122225b53b303e49.txt` is copied into `_site` by the generator, and the Deploy site workflow POSTs the 40 sitemap URLs to IndexNow right after `deploy-pages`.

## Verification

- `go test ./tools/sitegen/...`
- `go run ./tools/sitegen -out _site` then `test -f _site/e4ea216d1f3f5f6f122225b53b303e49.txt`

## Added

- Social preview card for GitHub link shares (`.github/social-preview.png`, 1280x640 PNG): navy grid background, accent bar in the 9RouterX blue, title, tagline and the 400+ providers / 245 free models / auto failover line.

## Verification

- `file` reports PNG 1280x640, 450 KB (under the 1 MB GitHub limit); card margin 80 px, text checked visually for clipping.
- The image is committed only; GitHub social preview upload stays a manual repository setting.

### Fixed

- The proxy-pool rotation registry now keys databases weakly and removes its entry when the database handle is collected, so repeated database lifecycles no longer retain closed handles.

### Fixed

- Testing a pool whose URLs are all health-disabled now reports that no URL is usable instead of claiming the pool has no URLs configured.

### Changed

- Strengthened the random-strategy test: it now rejects unusable selections, requires both usable URLs to be selected, and keeps drawing after the first repeat.

### Fixed

- The dashboard probe cursor is now shared per database and pool like the production cursor, so probing a freshly-read pool row no longer restarts at the first URL.

### Fixed

- An assigned edge-relay pool with no usable URL no longer falls back to the legacy per-connection relay in the provider config; config and client now agree on refusing the request.

### Fixed

- GHE Copilot credential renewal now carries the request's already-resolved egress (relay memo and multi-pool binding) across the connection rebuild, instead of resolving it a second time and advancing the pool cursor twice.

### Fixed

- Connection probes no longer fall through to the connection proxy or the host's own egress when the bound proxy pool has no usable URL; the probe reports the pool problem instead.

### Fixed
- The OpenCode Zen quota reader now calls `GET https://opencode.ai/zen/go/v1/usage` instead of `/zen/v1/usage`, which answers 404 and left every Zen connection with "usage API error (404)" while chat traffic worked.
- `zenUsageURLFromBase` rewrites a `/zen/v1` connection base to `/zen/go/v1` only for the opencode.ai origin; a relay that proxies `/zen/v1/chat/completions` keeps its own `/zen/v1/usage` route.

### Verification
- `TestZenUsageURLFromBase` covers the official lane, an `api.opencode.ai` subdomain, a plain relay, a relay on `/zen/v1`, the no-suffix case and an empty base.
- `TestOpenCodeZenQuotaParsesProviderShape` (integration build tag) keeps its `127.0.0.1` stand-in on `/zen/v1/usage`, which asserts the custom-endpoint branch.
- `go build ./...`, `go test ./internal/handlers/dashboard/`, `go test -tags integration ./internal/integration/ -run TestOpenCodeZen` and `gofmt` all clean.

# perf(notifications): one batched quota read instead of one query set per key

`scanKeys` called `GetApiKeyTokenUsageByID` inside its loop over every active
key, and that reader costs three queries plus a ledger index scan per row. It
now collects the keys that carry a token quota and reads them once with
`GetApiKeyTokenUsageForKeys` (two statements for the whole set). A failed batch
leaves the map empty, which under-reports exactly like the per-key read did
when it errored, so a database problem cannot raise a false quota alert.

# perf(chat): no re-select for model locks in the combo fallback

The combo fallback loop read each candidate's model lock with
`IsConnectionModelLocked`, which re-selected `providerConnections` by id (once
or twice per connection attempt) and re-parsed the `data` blob every time. The
row is already loaded as `picked.Data`, so the lock is now read from it with
the same `ConnectionModelLocked` helper the query path uses.

The `backoffLevel` read in the account fallback deliberately stays a by-id
query after the attempt: a concurrent request may have raised the level while
this one was in flight, and the cooldown write must build on the latest value.

# Random pool strategy stays random with disabled URLs

- **Fixed** `NextUsableURL` falling back to strict round-robin whenever any URL was health-disabled, even for a pool whose strategy is `random`. The pool-level strategy promised randomness that the filtered URL path silently dropped.
- The filtered path now mirrors `NextURL`'s random branch over the usable URLs (and keeps the round-robin fallback if the system random source errors).
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextUsableURL_KeepsRandomStrategy` (round-robin over two usable URLs never repeats back-to-back; a random pick does so almost surely); `TestNextUsableURL_SkipsDisabled` still green; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# One normalization for pool strategies

- **Fixed** `NextURL` comparing `p.Strategy == "random"` exactly while `IsProxyPoolRotation` accepted mixed case and surrounding spaces. A pool saved as `" Random "` counted as a rotating pool but every URL pick was round-robin.
- Both now use `normalizePoolStrategy` (lowercase + trim), so the strategy is read the same way at the pool level and the URL level.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextURL_NormalizesRandomStrategy` (round-robin strictly alternates, a random strategy repeats back-to-back with overwhelming probability); then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# Pool rotation starts at the first URL

- **Fixed** the round-robin counter being used after increment, so the first pick after start (or restart) was `URLs[1]` and index 0 was only reached after a full cycle. Both `NextURL` and the usable-URL path are now zero-based.
- `TestNextURL_RoundRobin` asserted the old off-by-one sequence; its expectation now encodes the correct `a, b, c, a` order instead of being relaxed.
- No dependency added; `go.mod` untouched.

Verification: `TestNextURL_RoundRobin` red with the corrected expectation, green after the fix; `TestNextUsableURL_SkipsDisabled` still green; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# Dashboard probes use their own rotation cursor

- **Fixed** the dashboard pool test and connection probe consuming slots of the data plane's round-robin cursor. Every "test" click advanced the same `ProxyPool.index` production uses, so the order real requests saw was no longer a pure round-robin.
- Probes now call `NextProbeURL`, which walks the usable URLs with a separate `probeIndex`; production rotation is untouched. It still skips URLs the health sweeper disabled.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestNextProbeURL_DoesNotAdvanceRotation` (with a temporary delegate to `NextUsableURL` to prove the assertion fails), guard `TestNextProbeURL_SkipsDisabled`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# Provider rotation skips pools with no usable URL

- **Fixed** `ActivePoolIDs` treating a pool as a rotation candidate whenever it carried any URL string, even when the health sweeper had disabled every one of them. Such a pool cannot serve a request, so it took a share of the traffic and the single-pool resolver then failed the whole request instead of using the next pool.
- The filter now mirrors `GetProxyPool` precedence (`urls` first, legacy `proxyUrl` fallback) and ignores URLs marked `disabled` in `data.health`.
- Partial pools stay in rotation; `NextUsableURL` still avoids their disabled URLs.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestResolveProviderProxyPoolID_SkipsPoolWithOnlyDisabledURLs`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# Proxy pools are read fresh, rotation is scoped per database

- **Fixed** `GetProxyPool` returning a cached pool object over the freshly read row: a pool edited by another writer sharing the database (dashboard, sweeper) stayed stale until restart, and two databases holding the same pool id returned each other's pool. The value is now always the row just read.
- **Fixed** the round-robin cursor being carried by that cached object: it lives in `proxyPoolRotations`, keyed by database handle and pool id, so rotation survives fresh reads, stays isolated between databases, and a concurrent `LoadOrStore` can no longer resurrect a deleted pool.
- **Kept** existing behavior: a pool not obtained through `GetProxyPool` still rotates on its own counter.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestGetProxyPool_ReadsFreshRow`, `TestGetProxyPool_IsScopedToItsDatabase`; guard `TestGetProxyPool_KeepsRotationAcrossReads`; then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# One relay pick per request

- **Fixed** edge-relay selection advancing the pool cursor twice per request: the provider config and the client both drew a URL from the same pool, so with an even URL count the client only ever saw half of them and the config could name a different relay than the one actually dialed. Both now share one memoized pick (`ConnectionData.ResolvedRelayURL`).
- **Fixed** the relay pick ignoring health-disabled URLs: it now goes through `NextUsableURL`, the same filter the dial path uses, so a URL the sweeper parked is never selected.
- No dependency added; `go.mod` untouched.

Verification: red-first `TestRelayURLIsPickedOncePerRequest` / `TestRelayURLSkipsDisabledURL`, then `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev origin/main` clean.

# Agent memory over the stored web sessions

- **Added** `internal/agentmemory`: deterministic topic extraction and cosine similarity in pure Go (no model, no ONNX, no cgo), plus a JSON memory store with per-record cursors and per-provider dedupe. Credential-looking runs are never kept.
- **Added** `sessionvault.List` over every provider, sharing the row scan with `ListByProvider`; reads still go through the existing unseal path.
- **Added** dashboard endpoints `GET /api/sessions` (metadata only), `GET /api/sessions/memories`, `POST /api/sessions/distill`.
- **Added** the read-only Sessions dashboard page listing stored sessions and distilled memories, with one explicit Distill button. Default stays OFF: no file, no run, no change to existing behavior.
- **Fixed** nothing else; no dependency added, `go.mod` untouched.

Verification: `go test ./...`, `go vet ./...`, `go build ./...`; `tsc -b`, `vite build`, `oxlint`; `golangci-lint` on the touched packages.

## Added
- `internal/library`: MCP server definitions are stored once (a JSON file under the data dir) and injected into clients by the adapters' own `Apply` via `Options.MCPServers` — no second writer. `crush` and `opencode` carry the entries (`mcp.<name>`); `Reset` removes them. No definitions file means no definitions, and `Inject` then touches nothing. Claude Code's user-scope file and codex's TOML arrays are out of reach of the existing write paths, so they are not written.

## Verification
- `go test ./internal/clientconfig ./internal/library -count=1`
- `golangci-lint run ./internal/library/... ./internal/clientconfig/...` → 0 issues
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`

## Added
- `internal/handoff`: the listening socket is handed from one gateway process to its replacement over a unix socket (pointer, SCM_RIGHTS, ack), so a restart never closes the port. LISTEN_FDS fd 3 is taken too. Opt-in via `9ROUTERX_HANDOFF=1`; Windows is a stub that falls back to the old restart path, and without the env the start-shutdown order is unchanged.

## Verification
- `go test ./internal/handoff -count=1` (Windows stub locally; the unix path runs in the Linux CI, including a two-process restart that never refuses a connection)
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`

## Added
- `internal/freeresilience`: the recovery scheduler now waits for the remaining time to the next aligned instant instead of a fixed tick, on one injected clock, so a late pass does not push the next one out and loops sharing an interval wake together.

## Verification
- `go test ./internal/freeresilience -run Scheduler -count=1`
- `go vet ./...`, `go build ./...`, `go test ./... -count=1`

## Added
- Three push destinations in the webhook fan-out: Pushover, DingTalk and ServerChan, selectable from the dashboard's webhook target form like the existing channels.

## Changed
- `postJSON` now delegates to a shared `postRaw`, so a form-encoded adapter gets the same SSRF guard, timeout and non-2xx reporting as the JSON ones.

## Verification
- `go test ./internal/webhooks -count=1`
- `npm run build` (web), `go build ./...`, `go vet ./...`, `go test ./... -count=1`

## Added
- Tune advisor: `GET /api/tune` replays this router's usage history and advises a compaction window per model, with the cost curve behind the pick. Read-only — it never writes config or settings.

## Verification
- `go test ./internal/tune ./internal/db ./internal/handlers/dashboard -count=1`
- `go vet ./...`, `go test ./... -count=1`

## Added
- Budget windows can now follow a provider's reported quota reset: when a connection carries a `quotas` snapshot with `resetAt`, the per-period budget window ends exactly at that instant instead of calendar midnight. Without a reported window the calendar window is unchanged. Reroute-on-breach behavior is untouched.

## Verification
- `go test ./internal/budget -count=1`
- `go test ./internal/middleware -count=1`
- `go vet ./...`, `go test ./... -count=1`

## Added
- Three opt-in combo routing strategies ported from magpie: `freefirst` (spend free models before paid), `freeexpiring` (free quota lost soonest first) and `freecheapest` (free, then the cheapest paid, ties by soonest window). The dashboard lists all three.

## Verification
- `go test ./internal/routing -run TestOrderFree -count=1`
- `go test ./internal/handlers/chat -count=1`
- `go vet ./...`, `go test ./... -count=1`

## Fixed
- Return 404 when deleting an api key id that does not exist.

## Verification
- `go test ./internal/handlers/dashboard -run TestHandleDeleteApiKey_MissingReturns404 -count=1`
- Full local gates: `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `golangci-lint run --new-from-rev=HEAD ./...`.

## Fixed
- Redact `jwtSecret` from dashboard settings responses and settings-history rows.

## Verification
- `go test ./internal/handlers/dashboard -run TestSettingsJWTSecretRedaction -count=1`
- Full local gates: `go build ./...`, `go vet ./...`, `go test ./... -count=1`.

## Changed

- `LICENSE` is now the plain MIT text with the four copyright lines, so GitHub detects the license as MIT. The note about the 9router and 9router-go origin was removed from that file only. It is still in `ATTRIBUTION.md` and the README License section, and no copyright notice was removed.

## Changed

- The muse.ai Hatch lane is published as `muse-hatch`. `musat-web` and `musat` remain valid entry points, and the legacy `muse-web` id still resolves to `yiyan-web`.

## Verification

- `go test ./internal/providers -count=1`
- `go build ./...`, `go vet ./internal/providers/...`

## Added

- ACP stdio lanes for the local `devin`, `agy`, and `opencode` CLIs (`devin-cli`, `agy-acp`, `opencode-acp`), with per-CLI model selection, streamed text, and gateway-answered permission requests.

## Verification

- `go test ./...`, `go build ./...`, `go vet` on the touched packages.
- Mock stdio test covers all three model-selection modes, permission reject/allow, update parsing, and the non-stream HTTP path.

### AutoClaw OAuth provider

Adds `autoclaw` (alias `au`), the Z.ai GLM lane that speaks AutoClaw's native
desktop protocol. The provider ships with its OAuth exchange and loopback
callback listener, lazy refresh-token rotation persisted back to the sealed
connection, the streaming executor, model capabilities, dashboard captcha
flow, and registry entries. It stays inactive until the owner connects a Z.ai
account.

### Google AI Ultra plan provider

Adds `google-ai-plan` (alias `gaip`), the per-user-quota lane on the Gemini
Interactions API. The provider ships with its DPoP-bound OAuth exchange, the
Interactions executor, model capabilities for Flash-Lite, dashboard usage
reporting, and registry entries. It stays inactive until the owner connects a
Google AI Ultra account.

### Cursor: refresh the session token with DPoP

Cursor connections imported with a refresh token and a DPoP key now renew
themselves. The import handler stores `refreshToken` and `dpopJwk` alongside the
access token, decrypting Cursor's Safe Storage values when the local state
database is read, and the OAuth refresher exchanges `session_rt_…` tokens at
`api2.cursor.sh/auth/exchange_user_api_key` with a signed DPoP proof.

## Added
- Cursor IDE (`cursor`, alias `cu`) gets its wire executor: the AgentService `Run` ConnectRPC lane over HTTP/2 with the Cursor checksum headers, the hand-rolled protobuf request/response codec, the safe-storage session primitives (secret envelope, DPoP proof, Connect trailers), and the composer-thinking stream mapping. The provider leaves the hidden catalog again now that Check All can speak the real protocol.

## Verification
- `go test -count=1 ./internal/proxy/executor -run Cursor`
- `go test ./...`, `go vet ./...`, `go build ./...`

## Changed

- The project site now lives at `https://9routerx.yanstd.dev`. Canonical URLs, `og:url`, the sitemap, `llms.txt`, the JSON-LD author link, the 404 page (root-absolute paths now start at `/`), the Pages workflow assertions, the README and the translated docs all use the new address. The old `yanstd888.github.io/9routerx` address is redirected by GitHub Pages.

## Verification

- `go test ./tools/sitegen/...` and the generated-site assertions in the `Deploy site` workflow pass on the PR (canonical, `og:url` and sitemap root name the new host).

Add OpenDesign Cloud (`opendesign`, alias `od`): the dual-plane executor that
sends model traffic to amr-link.open-design.ai with the runtime key and reads
the Design Plan allowance with the control key, per-model lane selection
(chat / Responses / Anthropic messages), the device flow that returns both
keys, and a usage reader for the control plane.

## Added
- Command Code Go (`commandcode-go`, alias `cmc-go`) joins the OAuth providers: the studio key (`user_...`) signs in at `commandcode.ai/studio`, and the CLI `/v1/generate` lane sends the 1.96.2 CLI identity headers with a per-conversation `x-session-id` plus project slug/taste-learning hints. The OAuth handler mints or echoes `state`, redirects through the dashboard `/callback`, and validates the pasted callback (apiKey/state required, explicit errors surfaced); the dashboard auto-import reads a local Command Code config when present.

## Verification
- `go test -count=1 ./internal/providers ./internal/proxy/executor ./internal/handlers/oauth ./internal/handlers -run 'CommandCode|Commandcode'`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`

## Fixed
- A Moonshot platform API key on a `kimi` connection now reaches `api.moonshot.ai` (`/v1/chat/completions` or `/v1/responses` by lane) instead of the Kimi Code endpoint, which rejects platform keys. The split is gated on an `apikey` credential whose key is not a Kimi Code key (`sk-kimi-...`), so Kimi Code keys and OAuth access tokens keep their existing endpoints.

## Verification
- `go test -count=1 ./internal/providers ./internal/proxy/executor -run 'Kimi|Platform'`
- `go test ./...`, `go vet ./...`, `go build ./...`

## Fixed
- Ollama's native NDJSON streams (`ollama`, `ollama-local`) now relay to the client as sent, keeping the upstream media type, instead of being read as one JSON document and failing with a 502 "unparseable body with status 200". The exemption stays scoped to the Ollama family, so NDJSON from any other provider still fails over.

## Verification
- `go test -count=1 ./internal/proxy/executor -run OllamaNDJSON`
- `go test ./internal/proxy/...`, `go vet ./internal/proxy/...`, `go build ./...`

## Added
- Desearch (`desearch`) joins the web-search providers: `https://api.desearch.ai/web` takes a raw bearer key and answers GET requests, so the search lane maps `query`/`prompt` and `offset` (0-100, sent as `start`) onto the query string and forwards no body.

## Verification
- `go test -count=1 ./internal/handlers/media -run Desearch`
- `go test -count=1 ./internal/providers -run Desearch`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`

## Added
- Atlara (`atlara`) joins the API-key providers: one bearer key reaches open models (DeepSeek, GLM, Qwen) plus Claude, GPT and Gemini over the OpenAI-compatible endpoint `https://api.atlara.ai/v1/chat/completions`, with keyed live catalogue discovery at `/v1/models` and passthrough model ids.

## Verification
- `go test -count=1 ./internal/providers -run Atlara`
- `go test -count=1 ./internal/proxy/executor -run ForwardAtlara`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`

## Added
- Nodecode (`nodecode`) joins the API-key providers: a zero-data-retention OpenAI-compatible endpoint at `https://api.nodecode.ai/v1/chat/completions` serving Cyber v1 (`nodecode-cyber-v1`), with the public `/v1/models` metadata feed and passthrough model ids.

## Verification
- `go test -count=1 ./internal/providers -run Nodecode`
- `go test -count=1 ./internal/proxy/executor -run ForwardNodecode`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`

## Added
- TOTU AI (`totu-ai`) joins the API-key providers: one bearer key reaches every model id the NewAPI gateway sells, addressed provider-prefixed (`openai/gpt-5`, `anthropic/claude-opus-4.8`, `google/gemini-3.6-flash`). The keyed `/v1/models` feed is the live catalogue and any id the account holds is accepted (`passthroughModels`), so the three seed rows stay a hint.

## Verification
- `go test -count=1 ./internal/providers -run Totu`
- `go test -count=1 ./internal/proxy/executor -run ForwardTotuAI`
- `go test ./...`, `go vet ./...`, `go build ./...`
- `bun test src/lib/providers.test.ts`; `bun run ratchet:svelte`

## Fixed
- Dashboard requests no longer send the stored engine API key, so an open install stays usable after the first key is created (#366).

## Verification
- `bun test src/api/client.test.ts`
- `bun run check:svelte` and `bun run ratchet:svelte`

# fix(db): row loops now surface iteration errors

`rowserrcheck`/`sqlclosecheck` over `internal/db` found six readers that
returned partially-read data as complete when iteration failed mid-stream
(the active proxy-pool cache, both TopSavers aggregations, the
combo-column probe) and two that skipped `rows.Close` on error paths
(combo-member rename, connection-DEK rewrap). Each reader now runs inside
a closure with `defer rows.Close()` and propagates `rows.Err()`; three
test readers now fail on iteration error instead of asserting on a
partial slice. Happy-path behaviour is unchanged.

## Added

- SubQ provider: OpenAI-compatible API-key lane for SubQ Savant
  (`subq-savant-1.4`, alias `subq-savant-latest`) at
  `https://api.subq.ai/v1/chat/completions`, with a 4M-token context,
  always-on reasoning (`reasoning_effort` low/high/max), vision/file input,
  tools. The vendor documents every Savant rate as free, so no pricing
  entry is recorded. Temperature is fixed at 1 upstream, so other values are
  dropped before forwarding and generic effort levels are mapped onto
  low/high/max. The Snap decision model is not a chat model and is filtered
  out of the live catalogue.

## Verification

- `go test ./internal/providers/ -run 'TestSubq|TestFilterSubq' -count=1`
- `go test ./internal/proxy/executor/ -run 'TestNormalizeSubq|TestForwardSubQ' -count=1`

harden(media): release the dial response body defensively on a failed Gemini Live dial

`liveSTTSession.run` discarded the `*http.Response` returned by
gorilla/websocket's `DialContext` on failure. In the pinned gorilla version the
connection is already closed on a non-101 handshake and the returned body owns
no resource, so this is not a leak fix today - it is defensive hygiene that
keeps the failure path correct if the dialer's behaviour changes. The response
body is now closed before returning the 502, and the code comment says why.

### Added

- **OpenCode Console OAuth** for `opencode-go` and `opencode-zen`: both providers now
  support the Console device grant alongside API keys, store the account and
  organization identity on the connection, and refresh through the JSON token grant.

### Verification

- `go test ./...`
- `go build ./...`, `go vet ./...`

## Added
- JetBrains AI (Grazie Lite) OAuth provider: fixed loopback PKCE, license provisioning from the id_token, Grazie JWT refresh, usage probe and request shaping.

## Verification
- `go test -count=1 ./internal/providers/ ./internal/proxy/oauth/ ./internal/handlers/oauth/ ./internal/proxy/executor/`
- New tests cover license provisioning/fallback, refresh re-provisioning, JS-style request coercion, callback-code cleaning and unissued-state rejection.

### Added

- **Qoder Teams** (`qoder-team`, alias `qdteam`) as a third Qoder deployment, next to
  `qoder` and `qoder-cn`. It signs in through the Qoder CN account page and talks to the
  CN gateway, and its connection rows keep the organization label so a Teams account
  does not collide with the operator's personal Qoder CN account.

### Verification

- `go test -p 1 ./...` (split in two package sets), `go build ./...`
- `bun test src/lib/providers.test.ts` (19 pass)
- `go run ./tools/sitegen/providercount -write` (provider total 402 → 403, oauth 36 → 37)

## Added

- Helbi provider: OpenAI-compatible API-key lane with the live catalogue at
  `https://api.helbi.id/v1/models`.

## Verification

- `go test -p 1 ./...` (full suite, split in two runs; both pass)
- `go build ./...`
- `go run ./tools/sitegen/providercount -write` (provider total 401 -> 402)

## Fixed
- Translator body rewriters preserve integers above 2^53, and RTK truncation stays on UTF-8 rune boundaries.

## Verification
- New number-preservation and RTK UTF-8 tests fail on main and pass with the fix; translator and tokensaver packages pass.

## Fixed
- Renaming a provider node now rewrites all combo members by provider prefix, including discovered models, without corrupting members that merely contain the old id mid-string.

## Verification
- New table-driven rename test fails on main in all three cases and passes with the fix; internal/db package passes.

## Fixed
- Settings history now records nested strategy/override mutations, and rollback works for values larger than 4KB.

## Verification
- New settings_history_snapshot_test.go fails on main and passes with the fix; internal/db package passes.

## Fixed
- Truncated upstream web streams now surface as errors instead of a clean finish, and the CommandCode scanner buffer matches the other lanes at 10MB.

## Verification
- New stream_truncation_test.go covers every lane; all fail on main and pass with the fix.

## Fixed
- Backup export/import now carries all API key governance columns and combo budget columns, so a restore no longer silently lifts expiry, IP whitelist, request limits, or budget ceilings.

## Verification
- New round-trip test in `settings_backup_governance_test.go` fails on main with 20 assertions and passes with the fix, including legacy payload import.

## Fixed
- The GitLab PKCE exchange now applies the same SSRF guard to its base URL as the GitLab PAT path, and dials token/userinfo requests through the safe transport.

## Verification
- New regression test `TestHandlePKCEExchangeGitlab_RefusesInternalBaseURL` fails on main (internal server dialed) and passes with the fix; full `internal/handlers/oauth` package passes.

## Fixed
- System-prompt injection no longer rounds integers above 2^53 elsewhere in the request body, and fails open instead of panicking on a null body.

## Verification
- New regression tests in `prompts_number_preservation_test.go` fail on main and pass with the fix; full `internal/tokensaver` package passes.

## Added

- ChatGPT plan (SIWC) provider lane: OAuth PKCE sign-in with the `resource`
  parameter, nonce and id_token claim checks, and a refresh bound to the
  `oaiapp_` client and `earliest_refresh_at` gate.
- Responses API executor for the plan lane with the plan endpoint's field
  omissions, tool whitelist, and `store: false` / `stream: true` contract.

## Verification

- `go test ./internal/handlers/oauth ./internal/providers ./internal/proxy/oauth ./internal/proxy/executor`
- `go build ./...`
- `go run ./tools/sitegen/providercount -write` (provider total 400 -> 401)
- `npm run check:svelte` matches `origin/main` (60 errors / 70 warnings,
  all pre-existing; only line numbers shift in ProviderDetailView.svelte)
- `bun test src scripts` (1017 pass) and `bun run build`

## Fixed
- clientconfig tests: close response bodies flagged by bodyclose (3 call sites); whole-tree bodyclose sweep is otherwise clean.

## Verification
- `golangci-lint --enable=bodyclose ./internal/clientconfig/` → 0 issues; `go test ./internal/clientconfig/` passes.

## Fixed
- tokensaver: `InjectSystemPromptClaude` no longer panics (`assignment to entry in nil map`) on a `null` request body; it returns the body unchanged like the unsupported-shape branch.

## Verification
- Regression test covers `null`, ` null `, `\nnull\n`; proof by removal shows the panic without the guard; full package suite + vet clean.

## Changed

- Rename the Baidu Yiyan/ERNIE web provider from `muse-web` to `yiyan-web`.
  `muse-web` and `mweb` remain request aliases, and stored `muse-web`
  connections migrate to the canonical id on boot.

## Verification

- `go test ./internal/providers ./internal/proxy/executor ./internal/webexec ./internal/browserlogin ./internal/db ./internal/sessionvault ./internal/handlers/dashboard`
- `go test ./...`
- `go build ./...`
- `npm run check:svelte` reports no diagnostics in the touched web files.

## Fixed
- CI: bump actions/checkout v4→v5 and actions/setup-go v5→v6 (tag-pinned usages) to clear the Node.js 20 deprecation warning on every job.

## Verification
- Workflow YAML parses; no other changes.

## Changed
- gofmt applied to the Go files that carry no pre-existing errcheck/staticcheck finding (57 files on the current main), so the `--new-from-rev` lint ratchet stays green while the tree gets cleaner.

## Verification
- `gofmt -l` over every changed file is empty; `go build ./...` passes.
- Files with pre-existing findings are excluded until those findings are paid down; reformatting them would resurface every finding as "new" in the ratchet.

## Changed

- gofmt `internal/handlers/oauth/authcode.go` after the Google client-secret
  literal change. Formatting only; no value or behavior change.

## Verification

- `gofmt -l internal/handlers/oauth/authcode.go` prints nothing.
- `go build ./...`.

## Changed

- `executor.SanitizeClaudeThinking` / `SanitizeClaudeThinkingBody` normalize the
  `thinking` object before a Claude Messages call: `display` is removed when
  thinking is disabled, adaptive thinking is clamped to `summarized`/`omitted`,
  and non-adaptive thinking no longer forwards the experimental
  `updates`/`highlights` values.
- The chat fallback path applies the sanitizer only for Claude-shaped upstream
  bodies, before the thinking-summary beta flag is decided.
- Unchanged bodies stay byte-identical; changed bodies are re-marshalled with
  deterministic key ordering so the cached prompt prefix stays stable.

Signed thinking capture (`captureClaudeThinking` and its stream accumulator)
needs translator helpers that this tree does not have yet; it is deferred, not
silently dropped, and is listed in the parity disposition.

## Verification

- `go test ./internal/proxy/executor -run 'ClaudeThinking|SanitizeClaude' -count=1`.
- `go build ./...`.

## Changed

- New `internal/proxy/kiroidentity` package builds the Kiro IDE identity from a
  stable per-account seed (`clientId > refreshToken > profileArn > apiKey >
  accessToken`) instead of a static `kiro-cli/1.0.0` string.
- Kiro OAuth refresh (AWS SSO OIDC and social) sends the same User-Agent /
  `x-amz-user-agent` pair.
- Kiro inference sends the streaming identity instead of
  `AWS-SDK-JS/3.0.0 kiro-ide/1.0.0`, whose version is below Kiro's client gate.

## Verification

- `go test ./internal/proxy/kiroidentity ./internal/proxy/oauth ./internal/proxy -run Kiro -count=1`.
- `go build ./...`.

## Added

- GitHub Copilot requests now pick the lane from the model slug: GPT-6.x and
  GPT-5.5+ go to the Responses-native upstream, Claude models go to Copilot's
  native `/v1/messages`, and everything else keeps the OpenAI-compatible path.
- Context-overflow normalization applies on all three lanes.

## Verification

- `go test ./internal/proxy/executor -run 'Github|Copilot' -count=1`.
- New routing table test covers GPT-6.x, GPT-5.5+, the excluded bare GPT-5/5.4,
  and Claude detection with and without a provider prefix.

## Fixed

- The NVIDIA NIM executor now drops the seven top-level params NIM answers
  with 400 (`client_metadata`, `prompt_cache_key`, `service_tier`,
  `anthropic_beta`, `thinking_budget`, `user_id`, `custom_field`), removes the
  minimax `thinking` object it answers with 422, and restores numeric tool
  schema constraints that arrived as strings. Clean bodies are forwarded byte
  for byte.

## Verification

- `go test ./internal/proxy/executor -run 'Nvidia|NIM' -count=1` plus
  `TestWireBodiesAreDeterministic`.
- A table test covers each rejected param, the minimax-only thinking drop, the
  glm thinking passthrough, schema coercion and the byte-identical clean path.

## Fixed

- The Zed JSONL adapter now unwraps Zed's own envelopes: `{"event":...}`
  lines forward only the provider chunk, a `failed` status becomes an OpenAI
  error chunk, and `stream_ended` terminates the stream with `[DONE]` instead
  of being forwarded as an unknown event.

## Verification

- `go test ./internal/proxy/executor -run Zed -count=1`.
- The new envelope test failed on the old adapter (all three lines were
  forwarded verbatim) and passes after the change.

## Changed

- The Claude provider identity now reports `claude-cli/2.1.337` and carries the
  full `Anthropic-Beta` set from the Go reference, adding the flags the old
  eleven-token list was missing (context-1m, web-search, tool-search-tool,
  cache-keepalive, files-api, environments and the thinking/fallback families).

## Verification

- `go test ./internal/providers -run ClaudeFingerprint -count=1`.
- The beta set is a superset of the previous list; no existing flag was dropped.

## Added

- Kimi inference requests now carry the X-Msh telemetry block
  (`Platform`, `Version`, `Device-Name`, `Device-Model`, `Device-Id`) that the
  reference web client sends, using the connection's stored device id and
  leaving any pre-existing header untouched.

## Verification

- `go test ./internal/proxy/executor -run Kimi -count=1`.
- The test asserts the registry header map is copied, not mutated, and that a
  connection-pinned header wins over the default.

## Fixed

- The deepseek-web stealth identity now reports client version `2.10.2`,
  matching the current web bundle, instead of the stale `2.5.0` value that the
  site answers with a client-must-update toast.

## Verification

- `go test ./internal/proxy/executor -run DeepSeek -count=1`.
- The pinned client-block fixture and its assertion both carry `2.10.2`; the
  User-Agent is unchanged because it never embeds the client version.

## Changed

- Codex identity now resolves in layers: the `CODEX_CLIENT_VERSION`
  environment override wins, a background npm registry refresh caches the
  latest accepted version (last good wins), and the static `0.177.4` pin is the
  floor. The npm layer can be switched off with
  `CODEX_CLIENT_VERSION_AUTO=false`.

## Verification

- `go test ./internal/providers -run 'Codex|ClientIdentity' -count=1` covers env
  precedence, pin fallback, a mock registry refresh, last-good-wins and version
  comparison.
- `go test ./internal/handlers/media -run CodexSTT`, plus the chat and dashboard
  packages, stay green with the layered identity.

## Added

- `glm-plan` is now an alias for the `zcode` lane, so GLM plan credentials
  have a named entrance. The `glm` apikey provider is unchanged.

## Changed

- Firecrawl now targets the v2 API: `BaseURL` and `FetchURL` point at
  `https://api.firecrawl.dev/v2` and `/v2/scrape`, matching the current
  upstream registry entry.

## Fixed

- `gemini-cli` and `antigravity` chat now target
  `cloudcode-pa.googleapis.com`, the current Cloud Code host, instead of the
  legacy `daily-cloudcode-pa.googleapis.com` prefix.

## Notes

- The `daily-` host is kept where it is deliberate: Antigravity usage RPCs
  (the dashboard needs DAILY's real reset times) and the MITM interception
  map (the desktop client still resolves that host).

## Removed

- The `vx` and `vxp` aliases and their reverse entries no longer point at
  the removed vertex lanes.

## Verification

- `grep -rn '"vx"\|"vxp"\|vertex-partner\|"vertex"' --include='*.go' internal`
  leaves no alias or registry reverse-map hits; `dispatch_lane_test.go`
  still asserts that both vertex lanes are absent.

## Fixed

- fish-audio now declares the TTS endpoint explicitly, so the media
  handler no longer appends `/v1/audio/speech` to an endpoint that is
  already `/v1/tts`.

## Verification

- A guard test resolves the fish-audio TTS target through the handler's
  join rule and asserts it equals the configured `TTSURL`, and that the
  result does not contain `/tts/v1/audio/speech`. Before the config line
  the generic join produced exactly that doubled path.

## Fixed

- The Google OAuth client secret no longer carries a duplicated
  `GOCSPX-` prefix, so authorization and refresh requests send the
  single-prefix value expected by Google.

## Verification

- `grep -c GOCSPX- internal/handlers/oauth/authcode.go` reports one
  occurrence after the change.
- The secret value is not reproduced in this fragment, the commit, or
  the pull request.

## Fixed

- The mimo-free lane now targets `api.xiaomimimo.com` instead of the
  unresolvable `api.xiaomimimimo.com` host, and a guard test pins the
  handler endpoints to the correct host.

## Verification

- `grep -rn xiaomimimimo --include='*.go' .` returns no matches.
- Guard test compares the parsed host of both handler URLs with
  `api.xiaomimimo.com`; before the patch the host carried the repeated
  prefix and the assertion failed.

## Fixed
- The Freebuff region-flagged banner now explains how to recover: route the connection's egress through an allowed region first, retry the session, and switch accounts only if requests are still refused.

## Verification
- `npm run ratchet:svelte` (60 errors, baseline 63) and `npm run lint` in `web/`.
- Mocked dashboard render of the `country_blocked` state with the new hint visible.

### Pages site: redesign, SEO metadata and provider accuracy

- The landing page (`index.html`) now declares itself: its `canonical` and `og:url` name the site root instead of `readme.html`, and `sitemap.xml` lists the root URL instead of `/index.html`. The landing's JSON-LD is one `@graph` with `WebSite`, `Organization`, `SoftwareApplication` and a `FAQPage`.
- The landing FAQ and its `FAQPage` are built from the same six `wiki/faq.md` entries, so the structured data only describes questions a reader can see. `readme.html` now carries the README's own FAQ as its `FAQPage`, and `faq.html`'s `FAQPage` answers are plain text (no GEN marker comments, markdown links or code ticks).
- Landing numbers come from `tools/sitegen/counts.json`: 400 provider entries, 245 free models across 37 providers, 24 keyless models, 13 combo strategy options. The hardcoded catalog cards (91 API key, 28 OAuth, 4 web cookie) and the footer's "400 providers" are gone; the provider descriptions quote counts.json instead of a second registry scan that printed 390.
- Provider examples on the landing are provider IDs resolved against `provider_registry.go` and `freemodels.go` at build time; an example in the wrong category, hidden, or without free/keyless rows fails the build. This removes two false claims: Chutes AI as a free-tier example (it is an API-key entry with no free-catalog rows) and Gemini Web as keyless (it is a web-cookie lane; the keyless models belong to OpenCode, Blackbox and Antigravity).
- Redesigned landing: hero with the canonical sentence, "Run in 60 seconds" and "Read the docs" actions, a catalog readout and proof chips; sections for what it is, failover tiers (Subscription, Cheap, Free) with an illustrative request trace, token saver, providers, a four-step quickstart, benchmarks and comparisons, docs paths and FAQ. The headline scramble, typing effect, drifting glyphs, scroll reveals and the animated footer finale were removed.
- The landing and `faq.html` Docker commands set `HOST=0.0.0.0` (the default loopback listener is unreachable through a published port); `deploy-docker.md` and `deploy-render-vps.md` say the same, and the `go install 9routerx/proxy/...` lines (the module path has no dot, so it cannot be fetched) are replaced with the install script, npm or the container image.
- `wiki/index.md` publishes as `docs.html`, a docs hub of task-based learning paths, and the sidebar is regrouped into eight sections (Start here, Core concepts, Models & routing, Configuration, Deploy & operate, Reference, Comparisons, Project) from one table in `tools/sitegen/nav.go`. The desktop sidebar scrolls on its own when it is taller than the viewport.
- Every wiki page gets `og:title`, `og:description`, `og:url`, `og:type=article`, `og:image`, `twitter:card` and `twitter:image`; pages without a hand-written description use a `description:` frontmatter key or their first paragraph instead of "Read the 9RouterX guide to X". Breadcrumbs are Home › Docs › Page.
- `llms.txt` drops maintainer HTML comments and groups the documentation map by sidebar section; `llms-full.txt` drops GEN marker comments, including inside fenced diagrams.
- New `404.html` (noindex, root-absolute links, not in the sitemap).
- The site build now ships `site/fonts/*.woff2` and the README's raw-HTML `<img>` sources, so published pages no longer fall back to system fonts or show broken client logos; auto-generated descriptions truncate on a UTF-8 rune boundary instead of splitting a multi-byte character.
- `pages.yml` now also redeploys on `VERSION`, `docs/diagrams/**`, `docs/social/**`, `internal/providers/**`, `web/public/**`, `go.mod` and `go.sum`, asserts the root canonical, the root sitemap entry and comment-free `llms.txt`, and expects eight sidebar headings.
- Pinned by new tests in `tools/sitegen/pages_seo_test.go` (root canonical, in-page anchors, visible FAQ equals `FAQPage`, every `faq.md` question in its `FAQPage`, wiki Open Graph tags, descriptions, sidebar coverage, catalog examples against the registry, counts.json numbers, comment-free LLM files, 404, breadcrumbs).

### Docs

- README rewritten as a scannable front door (753 → about 430 lines): answer-first "What is 9RouterX?", a 60-second Quick Start, one capability table linking each wiki guide, Token Saver and failover sections, a dated benchmark summary, one-line-per-project comparisons with a "When not to use 9RouterX" list, Deployment, Security and Privacy, a documentation map, and a ten-question FAQ whose answers each name 9RouterX in the first sentence.
- Factual fixes: the Docker command now sets `HOST=0.0.0.0` (the gateway binds `127.0.0.1` when `HOST` is unset, inside the image too); the invalid `go install 9routerx/proxy/cmd/9routerx@latest` line is gone; the stale v1.8.4 "What's New" block is replaced by a live release badge; the Key Features table that an inserted MCP heading had broken is now one table; the Claude Cowork tile uses the Claude logo instead of the Copilot one; the token-saver figure is stated as "up to 40% on tool-heavy workloads" instead of an unqualified 20–40%; the first-login note now says `123456` applies to local logins only and that remote logins on the default password are refused.
- The environment-variable table moved to the wiki Operations page and was corrected against the code: semantic-cache and body-size limits are `9ROUTERX_`-prefixed plain byte counts, `9ROUTERX_ROUTE_HEADERS` turns the `x-9router-*` response headers off, the service backend value is `systemd-user`, and the `ROTATION_WINDOW`, `AUTOPRUNE_*`, `BURNIN_*` and `UPDATE_*` knobs are listed. The Chrome provisioning notes for browser lanes moved there too.
- Research references moved from the README to `ATTRIBUTION.md`; the hero SVG drops its decorative animation and the stale "13 AI coding CLIs" and unqualified "20-40%" labels; the request-flow SVG's MCP tool count is now a generated marker. The Indonesian README summary follows the new structure.
- Verification: provider counts stay on the `GEN:PROVIDERCOUNT` / `GEN:COMP` markers, the canonical sentence is unchanged, the free-provider directory still sums to 245, every README H2 has a `headingIcons` entry, every internal anchor resolves, and the client table keeps 28 local logos. The provider-category list now accounts for all 400 entries (including the sponsored placement), and `SECURITY.md` points at the surviving README security anchor. These were checked with a script that mirrors the sitegen tests; `go test ./tools/sitegen/...` is the gate before merge.

### Changed
- FreeMilk login form now explains how to capture the redirect URL (browser history or DevTools Network with Preserve log), the 10-minute single-use session limit, and shows a static hint under backend errors.

### Verification
- `cd web && bun run build`
- `cd web && bun run ratchet:svelte`
- Local dashboard with `FREEMILK_ENABLED=true`: before/after screenshots in `docs/screenshots/`.

## Fixed
- FreeMilk login sends `user_info` (email, name) alongside the Google identity token, and a rejected request now names the host that rejected it plus the safe Google OAuth error code.

## Verification
- `go test ./internal/providers/freemilk/... ./internal/handlers/oauth/... ./internal/handlers/media/...`
- `go build ./...`

### Benchmark

- The gateway comparison script now rejects runs where mock hits differ from successes, passes an explicit request timeout, warms up with unique payloads on the load-generator CPUs, and supports a dated results directory.

## Fixed
- `FitToolNames` skimmed the body for tool-related tokens before unmarshaling, but the branch was empty: every request paid the unmarshal even when nothing needed fitting (requests with no long names already returned before marshal). The body is now returned unchanged when none of the tokens is present.
- Review follow-up (yanstd888, coderabbitai): the restored fast path was too broad — it checked only quoted declaration tokens, so a history-only request with a long tool-result name (`role:"tool"` with `tool_call_id`, legacy `role:"function"`, or a Responses `custom_tool_call` input item) returned early and skipped fitting, letting >64-char names reach upstream (HTTP 400) with no restore map. The early return now fires only when no name-bearing shape can exist: every such shape contains the substring `tool` or `function`, and the Responses `input` array is gated explicitly because `applyName` records the `name` of any input item.

- Review follow-up (coderabbitai, 18 Des): a body that hides `tool`/`function` behind JSON unicode escapes (`"role":"\u0074ool"`) slipped past the raw substring scan while decoding still yields the same keys, so fitting was skipped. Escaped bodies now always take the decoding path (`\u` sentinel).
- Review follow-up (coderabbitai): the regression tests were rewritten as table-driven cases asserting the fitted name directly — decoded output, name differs from the original, length ≤ 64, and the restore map maps back to the original long name — instead of substring checks that could pass on an unchanged body.

## Verification
- `go test ./internal/translator/` passes, including the existing `TestFitToolNames_NoTools` and the fuzz entrypoints; `go build ./...` is clean.
- New regression tests (`TestFitToolNames_LongToolResultNameWithoutDeclarationTokens`, `TestFitToolNames_LongLegacyFunctionResultName`, `TestFitToolNames_LongCustomToolCallInputName`) fail against the previous token list and pass with the substring gate.
- `TestFitToolNames_HistoryOnlyLongNames` (table-driven: tool result, legacy function result, unicode-escaped role, custom_tool_call input) — the unicode case fails when the `\u` sentinel is removed and passes with it; full translator suite and `go vet` clean.

## Added

- Helbi provider: OpenAI-compatible API-key lane with the live catalogue at
  `https://api.helbi.id/v1/models`.

## Verification

- `go test -p 1 ./...` (full suite, split in two runs; both pass)
- `go build ./...`
- `go run ./tools/sitegen/providercount -write` (provider total 401 -> 402)

## [v1.10.0] - 2026-12-17

### Docs

- README release headings drop hard-coded version numbers and the What's New block now describes the latest release. The changelog gains an Unreleased section for these edits.

## Added

- FreeMilk (`fm/`) lists six candidate chat models. The executor uses the signed-in account's catalog to select a mode, reports exhausted daily allowance and retries once after a successful 401 refresh.
- Access is off by default. Set `FREEMILK_ENABLED=true` and restart the gateway. In FreeMilk, choose **Login dengan Google**, sign in in the new tab, paste the full redirect URL and choose **Selesaikan login**.
- Adapted from caigee-cmd/cli2api at `bdbb1a0b` (MIT) and keicodex/freemilk-bridge at `5b62c76` (MIT, pool architecture reference). The client sends the reference client's public identity headers; the iOS attestation path is not used.

## Verification

- Local HTTP fixtures cover PKCE, SQLite storage, model selection, SSE, refresh and quota classification. Live sign-in and end-to-end chat remain owner-gated and unverified.

## Changed
- Raised the race detector job timeout from 25 to 40 minutes and the `go test -race` timeout from 20m to 35m, so a contended runner no longer cancels the suite mid-run and reports it as a failure.

## Verification
- The previous timeout canceled the job while `internal/handlers/chat` was still running, after `internal/db` had already taken ~640s.

## Changed
- The optional Docker Hub mirror now copies the GHCR manifest with `docker buildx imagetools create` instead of rebuilding the image, so both registries serve the same digest and GHCR stays the source of truth; the README lists both pull commands (#314).

## Verification
- Parsed `release.yml` as YAML, checked the mirror step stays gated on the Docker Hub secrets and a successful login with `continue-on-error`, and exercised the `type=raw,value=...` tag parsing. The real push needs the owner's Docker Hub secrets.

## Added
- Homebrew formula (`Formula/routerx.rb`) installing the released macOS/Linux Intel and ARM64 binaries, pinned to a real release with per-artifact checksums, plus installation notes in the wiki (#312).

## Verification
- Matched every formula URL and `sha256` against the release's `SHA256SUMS.txt`; Homebrew is unavailable on Windows, so the formula was not executed locally.

## Added
- Railway template configuration (`railway.json`) for the Dockerfile, with a `/health` check, a single replica and restart-on-failure policy; the Railway deployment notes now cover the `20128` port, the `/data` volume and the required variables (#313).

## Verification
- Parsed `railway.json`, checked the referenced Dockerfile exists, and cross-checked the documented port, volume, health path and env vars against the Render deployment notes.

## Added
- Unraid Community Apps template for the published GHCR image (`packaging/unraid/9routerx.xml`), mapping port `20128` and persisting `/data` (#311).

## Verification
- Parsed the XML and asserted the port, volume and environment against `Dockerfile` and `docker-compose.yml`.

## Added
- Brazilian Portuguese README summary and quickstart, plus the language switcher entry (#309).

## Verification
- Checked that inline-code tokens, generated provider counts and code blocks match the existing locale READMEs and the English README.

## Changed

- Hardened mobile self-update: resume downloads with HTTP Range, bound attempts by idle and total timeouts, retry only transient failures, and require a verified SHA256 before install. Digest selection now handles per-platform `sha256s` with a flat/default fallback.
- Backup and restore are now vault-safe: exports carry the three sealed credential column pairs verbatim and re-seal legacy plaintext slots when a vault is active; restore re-seals inside the same transaction and keeps credentials it cannot decrypt, reporting them instead of deleting them.
- Web: one dismissible notice after a restore that left credentials sealed with another machine key or stored as plaintext, with Indonesian and Chinese copy.

## Verification

- `go build ./...`
- `go test ./internal/updater ./internal/db ./internal/handlers/dashboard`
- `go test ./...`
- `go test -race ./internal/db/` and `go test -race ./internal/handlers/dashboard/` (Zig CC wrapper on Windows)
- `bun test src scripts` (1017 pass), `bunx oxlint --deny-warnings`, `bun run ratchet:svelte`

## Added

- A FreeMilk runtime switch on `/providers/freemilk`: the lane can be enabled
  or disabled from the dashboard without restarting, while
  `FREEMILK_ENABLED` still seeds the first start.

## Verification

- `go test ./internal/... -count=1` (race detector unavailable locally: no C compiler)
- `npm run build` and `npm run lint` in `web`

## Fixed

- Bump the web dev dependency `vite` from 8.3.5 to 8.3.7, clearing
  GHSA-p4f5-76q4-ffq7 (remote code execution when the Vite dev server is
  exposed to the network).

## Verification

- `bun install --frozen-lockfile`, `bun run build`, `bun test src scripts`,
  `bunx oxlint --deny-warnings`, `bun run ratchet:svelte`
- `go vet ./...` and `go test ./... -count=1`

### Docs

- Added a Spanish README (`docs/i18n/es/README.md`) and quickstart (`docs/i18n/es/quickstart.md`), with a language link from the root README.

### Docs

- Drafted the P2 GitHub surface checklist and eight good-first-issue drafts; no issues were created.

### Docs

- Added the monthly GEO baseline log template and linked it from the prompt set.

### Docs

- FAQ now answers the English GEO prompt set plus two Indonesian prompts; a test checks every answer reaches the FAQPage JSON-LD.

### Docs

- One canonical definition sentence is used across the README, citation, container labels, llms.txt, npm description, page metadata and JSON-LD; a test keeps the copies identical.

### Docs

- Remaining provider counts in the README, translations, diagrams and citation now come from the provider-count generator; the growth runbook no longer hard-codes a total.

## Added
- A **Free providers** browser in Providers, sourced from the awesome-free-ai catalog (`dist/providers.json`) with a 24-hour cache and a bundled fallback. Rows show verification status, limits, signup links, and either open the built-in provider's key form or hand an OpenAI-compatible link to the existing import review modal.

## Verification
- `bun test src/lib/freeProviders.test.ts` covers the 24h cache, stale-cache and bundled fallbacks, malformed payloads, and both action paths.
- Catalog payload is validated as untrusted input; an invalid payload is never cached.

## Changed
- README and its id/ja/zh-CN translations link the free AI catalog at https://github.com/yanstd888/awesome-free-ai.

## Verification
- Documentation-only link; no runtime behaviour changed.

## Changed

- Every published project number (providers, free models, keyless, OAuth, build targets, MCP tools, combo strategies) is now rendered by `GEN:PROVIDERCOUNT` markers across the README, wiki pages, translated READMEs and diagram SVGs. `site/llms.txt` and the npm package description are rewritten from the same generator output.
- MCP tool, build-target and combo-strategy counts are derived from their code (the MCP server, the Makefile and the dashboard strategy list) instead of being written by hand.

## Added

- `published_counts_test.go` fails when a published page carries an unmarked stale count, or when a marker is embedded inside a larger number such as a GitHub star count.

## Added
- `commandcode-goat` refreshes its model catalogue from the provider feed in the background, with a generator script for the checked-in snapshot.

## Changed
- Command Code version headers follow `COMMAND_CODE_VERSION`, then the npm registry cache, then the `1.96.0` compatibility floor instead of a pinned `1.88.0`.

## Fixed
- Stored `x-command-code-version: 1.88.0` overrides are migrated in memory, while other operator-chosen versions are preserved.

## Verification
- `go test ./... -count=1` (93 packages), `go build ./...`, `go vet ./...`, and `bun test src` (990 tests) pass.
- CI: Lint, Changelog fragment, Service tests (Windows), Build Docker image, Cross-compile, Race detector and test jobs pass; the integration job is rerun when its 10-minute suite budget expires.

## Changed
- Loop-built strings in the notrack stream/completion assembly, Gemini response translation, `tool_result` content detection and antigravity search answers accumulate with `strings.Builder` instead of `s += chunk` (quadratic). Measured ~626x on 5000 chunks of 100B; output bytes unchanged.
- Dropped a dead accumulator in `notrackFrames` and the pointless non-empty branch around the Gemini content append.

## Verification
- `go build ./...` clean; `go test ./internal/proxy/executor/ ./internal/translator/ ./internal/detection/ ./internal/handlers/media/` passes.

## Changed
- Removed unreferenced unexported declarations (helper functions, constants, struct fields) and the imports they kept alive, as flagged by `staticcheck` `U1000`. No behaviour changes.

## Verification
- `go build ./...` and `go vet ./...` are clean; every touched package passes `go test`; a `staticcheck -checks U1000` re-run reports no remaining non-test findings.

## Fixed
- Eight `io.ReadAll(resp.Body)` sites buffered an upstream response without a
  ceiling: musat image refs, headroom dashboard HTML, Bing/Google TTS pages and
  audio, the changelog fetch, the OAuth token refresh, and the Freebuff CLI code
  exchange. A misbehaving or hostile upstream could stream until the gateway ran
  out of memory. Each read is now bounded by `constants.MaxUpstreamBodyBytes`
  (10MB), the cap the other upstream reads already use.
- The musat image fetcher is the sharpest case: its ref is client-supplied, so
  the server behind it is chosen by the caller. An oversized body is now refused
  with an error that names the condition instead of being buffered.

## Verification
- `TestMusatResolveImageRefCapsClientSuppliedBody` serves 11MB from an httptest
  server: without the cap the whole body is buffered and an image is returned
  (15,379,116 base64 chars); with the cap the read is refused.
- `go test ./internal/proxy/executor/ ./internal/handlers/media/ ./internal/auth/
  ./internal/handlers/oauth/ ./internal/handlers/chat/` passes; `go build ./...`
  is clean.

## Fixed
- Dashboard update banner no longer serves a stale answer for up to 6h after a
  release: `/api/update/check` now uses `updater.RefreshCheck`, which bypasses
  the freshness window (single-flight, enabled setting and failure-fallback to
  the previous cache unchanged). Background ticker keeps cache-first behavior.

## Verification
- `TestRefreshCheck_BypassesFreshnessWindow` (internal/updater): fresh cache is
  a hit for `EnsureFreshCheck`, a forced fetch for `RefreshCheck`, and a
  disabled check never dials the channel.
- `go test ./internal/updater/ ./internal/handlers/dashboard/ -count=1`

## Fixed
- Classify the zcode empty success envelope (`{"code":0,"msg":"","logid":…}` with no completion body, JSON and stream lanes alike) as a retryable 502 with a message naming the condition, instead of surfacing it as a generic "first choice carries no content" model fault. Envelopes that also carry `messages` or `content`, and bodies without a `code` member, pass through untouched.
- Scope the empty-envelope 502's cooldown to the attempted model in the chat failover loop (`IsZcodeEmptyEnvelopeError`), instead of the account-wide rate-limit lock. An account cooldown here would park unrelated models, and a connection replaced in place while a stream attempt is outstanding would inherit the old credential's lock through the shared connection ID.

## Verification
- `TestZcodeEnvelopeError_emptySuccessEnvelopeIsARetryableFault` — two empty-envelope shapes report 502 with the named message.
- `TestZcodeEnvelopeError_envelopeWithCompletionPassesThrough` and `TestZcodeEnvelopeError_codelessBodyIsNotAnEnvelope` — pass-through preserved.
- `TestIsZcodeEmptyEnvelopeError_scopesOnlyTheEmptyEnvelope` — only the classified empty envelope is model-scoped; the generic empty-response 502 and other faults stay account-scoped.
- `TestApplyBudgetDowngradeReroutesToCheapest` now also asserts the returned routing model and that the rewritten body carries it.
- `go test ./internal/proxy/...`, `go test ./internal/handlers/chat/` and `go build ./...` clean.

## Added
- The Web Executors page can flip the global gate from the dashboard. The switch is stored (`webExecutorsEnabled`) and survives restarts; `ENABLE_WEB_EXECUTORS` still overrides two ways: `true` forces it on and `false` is the operator kill-switch.
- `GET /api/webexec` reports `globalEnabled`, and every web-executor 403 message now names both the dashboard toggle and the env variable.

## Verification
- `go test ./internal/proxy/executor/ ./internal/handlers/dashboard/ ./internal/handlers/chat/`: env/setting matrix, env-gated startup seed, restart restore, global toggle endpoint, status field, the three 403 messages, and the old musat/claude switches unchanged.
- `go build ./...`, `go vet`, and the full package gate stay green; the web build and bun tests pass.

## Added
- Connections can bind an ordered list of proxy pools (`providerSpecificData.proxyPoolIds`, max 16). Each request rotates to the next usable pool, and each pool keeps rotating across its own URLs, so rotation is hierarchical instead of picking one pool at apply time.
- A gated periodic sweep re-probes the URLs of active proxy pools and drops the ones that keep failing (opt-in, off by default).

## Fixed
- A proxy answering `407 Proxy Authentication Required` is now reported as an explicit proxy error instead of a raw upstream 502, and the request is never replayed direct while a proxy is assigned.
- Proxy URLs are redacted in debug logs (credentials and path removed).

## Verification
- `go test ./internal/handlers/chat/`: multi-pool dispatch, cache separation, pool dropout, hard error when nothing is usable.
- Existing single-pool rotation, active-pool and relay tests stay green without assertion changes.

## Fixed
- `musatResolveImageRef` fetched client-supplied image ref URLs with
  `http.DefaultClient`, so a caller could point the gateway at loopback,
  private-network or cloud-metadata addresses and read the answer back through
  the image it returns (SSRF). The fetch now uses an `http.Client` on
  `proxy.NewSafeTransport()`, whose dialer refuses private/reserved targets
  after DNS resolution, with the same `ALLOW_PRIVATE_NETWORKING` /
  loopback-context carve-outs every other guarded fetch in the repo honors.

## Verification
- `TestMusatResolveImageRefRefusesPrivateTargets` serves a local `httptest`
  image: without the fix the loopback fetch succeeds (test fails), with it the
  default context is refused and `proxy.WithAllowLoopback` still works.
- `go test ./internal/proxy/executor/` passes; `go build ./...` is clean.

## Changed

- The README badge that counts GitHub release asset downloads is now labelled "Downloads (release assets)" and links to the releases page, instead of claiming to count Docker pulls.
- The runtime image carries OCI labels (`title`, `description`, `source`, `url`, `licenses`, `version`), so GHCR and Docker Hub show what 9RouterX is and where it comes from.
- The release workflow passes the resolved version to the image build, keeping `org.opencontainers.image.version` in step with the tag.

## Changed

- Published competitor figures in the README, comparison wiki pages and diagram prose now come from `data/competitors.json`: a dated snapshot with the canonical repository, star count, catalog counts and the source for each number.
- OmniRoute catalog claims were refreshed from its current README (516 providers, 78 with free access, 304 free models, 22 routing strategies) instead of the older 375–380 / 1,400+ figures.

## Added

- `scripts/refresh-competitors.sh` updates star counts with `gh api` and regenerates the marked docs; the weekly `Competitor refresh` workflow opens a pull request instead of pushing to `main`.
- Comparison pages publish a visible `Last verified` date, and their TechArticle JSON-LD uses it as `dateModified`.

### Benchmark

- Added `benchmark/run_gateway_comparison.sh`: one command runs 9RouterX,
  OmniRoute and 9Router against a local mock upstream with pinned gateway
  versions, warmup, unique payloads, a mock hit counter, and median-of-runs
  summaries in `benchmark/results/<date>/`.
- `benchmark/runner.go` gained `-json`, `-unique` and `-warmup`; the mock
  upstream exposes `/__stats` and `/__reset` so a run is rejected when the
  mock saw fewer requests than the runner counted as successful (a cache or a
  deduplicating layer). Extra mock hits from retries or abandoned requests are
  reported instead of voiding the run.

## Changed

- `benchmark/RESULTS.md` now separates dated historical measurements from current release facts. Each table states its version, hardware (or that hardware was not recorded) and load generator.
- The 5,920 RPS `hey` result and the 13,216 RPS `runner.go` sample are labelled as different tools with different request budgets, so they are no longer presented as one number.
- Binary footprint is 56 MB for the v1.9.0 linux-amd64 release artifact, used consistently in the README, wiki and benchmark results. The obsolete 16 MB Go proxy figure was removed from the historical comparison.

## Fixed

- Removed the stale `cd go-proxy` instruction and updated the build path to `./proxy/cmd/9routerx/`.
- Fixed the `$GO_PROXY_DI` typo in `benchmark/run_comparison.sh`.

## [v1.8.4] - 2026-12-14

### Fixed provider test messages and Nous Research model discovery

- Model tests, connection checks and notifications display the provider's message when a failure arrives as a nested object. A rejected provider catalog request keeps the dashboard session active.
- Nous Research checks use a free one-token inference request and refresh rejected or expired OAuth credentials. Catalog reads use the inference models endpoint and preserve both routed and local model IDs so sync can restore available models without adding a second provider prefix.
- Dashboard probes and catalog requests use the same default User-Agent as chat while preserving provider overrides. Offline Go and Bun tests cover rejection, refresh, model discovery, sync and error display. Based on decolua/9router commit `165f9b90` and the local 9router-go and xrouter references.

---
bump: patch
---

### Cap the gptme top-level `role` at 2000 characters

- GPT.me rejected long system and developer prompts with HTTP 400 `too_long`.
  Following the official client, 9RouterX now joins the instructions and keeps
  the first 2000 characters. The conversation history stays intact.
- Offline payload tests cover the limit, empty prompts, joined instructions,
  multibyte text and unchanged messages.

### Added
- `musat-web` now honors `CHROME_PATH`, checks for a system browser and reuses a verified runtime before downloading Google Chrome for Testing Stable on first use. This follows decolua/9router at `1742745`. Both provider gates remain off by default. Set `BROWSER_AUTO_DOWNLOAD=false` to prevent downloads.

### Verification
- Offline Go tests cover lookup order, concurrent installation, failed downloads, executable verification, launch flags and the two provider gates. Live browser and muse.ai checks remain with the owner.

## Changed
- `scripts/bump-version.sh` now also updates `CITATION.cff` (`version`, and
  `date-released` for a stable bump) and `web/package.json`, the last two
  surfaces that still carried an old number by hand: the citation said 1.8.0
  while the release was 1.8.3, and the web workspace said 1.5.69.

## Verification
- Every other channel already derives from the same source, so nothing else
  needed a second number: GitHub releases and the npm package read the
  `v<version>` tag, and the GHCR/Docker image reads the `VERSION` file at
  build time (`Dockerfile` `ARG VERSION`).
- `./scripts/bump-version.sh 1.8.3` on a clean tree rewrites only
  `CITATION.cff` and `web/package.json` (the rest were already 1.8.3).

## [v1.8.3] - 2026-12-14

---
bump: patch
---
fix(proxy): harden SSE relay framing, terminal injection and error classification

Ported from the 9router-go reference where it had drifted ahead of 9RouterX:
- HeartbeatWriter is frame-aware: a keep-alive is only emitted on a blank
  line boundary (LF or CRLF, with a pending CR never split), so a heartbeat
  can no longer land inside an SSE frame. The /v1/responses lane now gets a
  response.in_progress keep-alive that reuses the real response identity
  instead of a comment line it cannot parse.
- Exactly one [DONE] reaches the client: the sentinel is always the
  canonical frame, finish() skips the tail once it was written, and a
  preceding blank line is ensured so a terminal chunk and [DONE] sent
  back-to-back cannot merge into one payload.
- An injected terminal reports finish_reason "tool_calls" when a non-empty
  tool_calls delta was relayed, and empty-string finish_reason/stop_reason no
  longer count as terminal.
- The content peeker now holds split frames until they parse, holds
  banner-shaped assistant text (an upstream fault delivered as HTTP 200
  text) so the turn retries instead of showing the client an error message
  as the answer, and reports provider in-band error frames through
  ErrStreamingInbandError so the combo chain stops instead of failing over.
- Pre-output billing-quota frames (insufficient_quota,
  credit_balance_exhausted) are swallowed and reported as
  ErrStreamingPreOutputQuota: the stream was never committed, so the combo
  rotates accounts; the same frame after output is final
  (ErrStreamingInbandError) and is never retried.
- 200-body error envelopes keep their own 4xx/5xx status (only `status`,
  never `code`), and Responses-API failures nested under response.error are
  recognized. A 200 with a success envelope (`code:0`) and no completion is
  no longer mistaken for an answer.
- The SSE scanner recycles its 64KB buffer and hands a single data line
  through without a join; the Gemini lane has a bare Google RPC terminal
  envelope (SSEFormatGemini) and the copier takes a per-lane format.

---
bump: patch
---
perf(dashboard): pace live quota reads per provider, not process-wide

The 250ms anti-fleet floor exists so one upstream does not see a burst from
many accounts behind one IP. A single global gate also serialized reads to
unrelated providers: with hundreds of connections one quota-tracker refresh
queued for minutes. Each provider now has its own gate (same floor and
jitter), so a provider's accounts stay paced together while different
upstreams proceed in parallel. Codex reset-credit reads share the codex gate.

---
bump: patch
---
fix(resilience): keep dashboard probes out of the provider breaker

A model check runs through the real chat lane, so it was both refused by an
open provider breaker and able to open one: checking many models of a provider
in bulk could 503 the next check of a healthy model (and healthy production
traffic) for the whole reset timeout. Probe requests now skip the breaker on
admission and reporting while still taking the account semaphore; production
traffic keeps the breaker exactly as before. The 503 message now names the
reason (provider circuit breaker vs account concurrency limit) and the retry
hint instead of a bare "provider temporarily unavailable".

If the account queue fills or the wait expires, a model re-check tries the
next eligible account. When no call can go out, the dashboard marks the
model untested and suggests retrying when a slot opens. A real upstream
failure still identifies the account that returned it.

---
bump: patch
---
fix(routing): restore saved provider settings and default to five requests per account

- The dashboard and gateway default to round robin with a sticky limit of 5.
  Built-in and custom providers inherit the profile strategy and limit
  independently. Saving unrelated profile edits leaves routing choices alone.
- Provider and media detail pages restore account rotation, the sticky limit,
  proxy pool and proxy rotation from raw settings on re-entry. They also
  accept parsed settings. New connections show their assigned proxy pool.
- Turning round robin off saves `fill-first` and clears both sticky keys.
  The saved `fallbackStrategy` takes precedence over stale parsed values.
- Each control patches only its own fields for one provider, preserving
  unrelated edits. Failed saves restore the last confirmed values.
- Connections saves under the provider ID and displays inherited settings
  on re-entry. Account and proxy choices survive a gateway restart.
- Chat and media skip unavailable and excluded accounts before counting a
  turn. A successful chat retry starts the replacement account's window.
  When only one account can serve requests, its five-request windows continue
  as other accounts recover.
- Looking up a custom prefix and recording a successful media response no
  longer spend extra turns in the same account's rotation window.
- Follows the provider and profile precedence in decolua/9router at
  `467e8ed`. 9RouterX uses round robin and 5 in place of upstream's
  `fill-first` and 3 defaults.

---
bump: patch
---
perf(tokensaver): gate injection and tool-output compression on literal prefilter

DetectInjection and CompressMessagesWithConfig now skip the JSON decode and
the regexp/filter walk when the raw body contains no literal any pattern or
compressible shape needs. A body carrying a backslash always takes the walk,
because JSON \uXXXX escapes decode to bytes the raw body does not contain.
The gates are over-approximations: they never skip a body the walk would act
on, pinned by TestInjectionGateMatchesEveryPattern and
TestRTKGateMatchesEveryCompressibleShape.

---
bump: patch
---
fix(tokensaver): never hand back a nil body from a failed marshal

System-prompt injection discarded the json.Marshal error and returned
(out, true): a marshal failure could give the caller a nil or partial body
marked as changed. Every injection now goes through marshalBody and reports
"unchanged" (or the original body) when it fails. The shell-find filter also
recognizes Windows path output (drive letters and backslash separators), so
find output from a Windows shell is compressed like its unix form.

---
bump: patch
---
fix(guardrails): judge Anthropic stream deltas and resolve single detector names

- Anthropic SSE deltas carry text in an object (text, thinking, partial_json);
  the frame scanner read only a bare string delta, so streamed text was never
  scanned, masked or blocked. Both the read and the rewrite now walk the
  object's member keys.
- A policy that names one detector (email, jailbreak_dan, ...) now resolves to
  the group that detector belongs to instead of matching nothing and silently
  running no detector at all. Names are deduplicated; unknown names pass
  through.

---
bump: patch
---
fix(translator): repair Kiro tool-use/tool-result pairing before dispatch

Kiro rejects a transcript whose toolUse is not answered in the very next
turn, or whose toolResult answers nothing, with TOOL_USE_RESULT_MISMATCH.
The converted history is now repaired: an unanswered toolUse gets a
synthetic error result, stray results are dropped, a user turn is inserted
between two assistant turns, and the final turn is always a user turn
(placeholder when the conversation ends on an assistant reply). The
developer role is also folded into the user turn like system, instead of
being dropped by the switch.

---
bump: patch
---
fix(translator): carry Claude top_p and stop_sequences and validate max_tokens

- The Claude→OpenAI conversion forwards top_p and stop_sequences
  (normalized to OpenAI's stop: a non-empty string or the non-empty members
  of the array).
- max_tokens is forwarded only when it is a positive whole number within
  int32; an invalid value is omitted so the upstream applies its own default
  instead of rejecting the request.

---
bump: patch
---
fix(translator): strip Responses-only schema keywords and normalize agent args

- NormalizeToolSchemasForProvider now strips uniqueItems from Responses-shaped
  tools[].parameters (Codex rejects it outright) and removes the Agent tool's
  isolation property for non-Anthropic targets, on both the chat-shaped
  function schema and the Anthropic-shaped input_schema.
- Agent/subagent tool arguments are normalized before dispatch: prompt aliases
  (task, instruction, content, message) and description aliases (title,
  summary, task_description, name, desc) fold into the canonical keys, a
  missing description is derived from the prompt, and echoed thought or
  explanation fields are dropped.

---
bump: patch
---
fix(translator): close streamed tool input, map finish_reason to Responses incomplete, lock usage estimates

- content_block_stop closes a tool_use that streamed no input_json_delta
  with arguments "{}" (once), instead of leaving "", which OpenAI clients
  cannot JSON-parse.
- The Responses terminal maps finish_reason "length" to max_output_tokens
  and "content_filter" to content_filter as response.incomplete; an
  already-set reason (a truncated tool call) is never overwritten.
- promptEstimateFor takes statesMu, matching SeedStreamPromptEstimate.
- Remote image URLs for Gemini fileData derive a concrete MIME type from
  the extension instead of image/*, which Antigravity rejects with 400.
- Claude message blocks use a denylist: only provably empty blocks are
  dropped, so unknown, container and inline-tool blocks survive.

---
bump: patch
---
fix(proxy): replay a request once when a pooled keep-alive socket was already reaped

An idle keep-alive socket the upstream edge closed (load-balancer idle
timeout, NAT mapping reaped) made the next request fail even though nothing
reached the provider. send now detects that shape (stdlib idle-close wording,
io.EOF, ECONNRESET or EPIPE anywhere in the error chain) and replays the
request exactly once on a fresh socket, after dropping the rest of the idle
set. Only a request whose body can be rebuilt (req.GetBody) is replayed; a
replay that still fails is reported once.

---
bump: patch
---
fix(proxy): align the Gemini relay lane with the shared converters

- The Gemini-native non-stream reply now goes through
  TranslateGeminiResponseToOpenAI (finishReason table and tool calls survive),
  classifies a 200 error envelope as a failure via InbandErrorFailure, and runs
  the shared EmptyUpstreamError gate unless the caller marked the answer final
  (WithEmptyCompletionAllowed).
- The Gemini stream accepts both bare payloads and raw `data:` lines, records
  TTFT on the request, and mirrors the translated output into ResponseBuf.
- Additional Gemini finish reasons (LANGUAGE, SPII, IMAGE_SAFETY,
  IMAGE_PROHIBITED_CONTENT, IMAGE_RECITATION) map to content_filter.

---
bump: patch
---
fix(proxy): escape the model id as one URL path segment

Gemini-native and OpenCode-Go Gemini URLs interpolated the resolved model id
raw: a "/" added a path segment, "?" started a query and "#" dropped the rest,
so the upstream could address a different resource than the gateway routed.
ModelURLSegment path-escapes the id and refuses empty, "." and "..", which
survive escaping and would be moved by path normalization; callers report a
request-scoped 422.

---
bump: patch
---
fix(providers): report what an upstream error is, not only how long to back off

ErrorClassification now carries Kind and Scope, aligned with 9router-go's
errclass vocabulary: what failed (auth, rate limit, quota exhausted, upstream,
timeout, bad request, context window, content filter, model unavailable) and
the narrowest resource it implicates (request, model, account, provider).
The cooldown verdict and ShouldFallback are unchanged; the vocabulary is
additive so routing, health and telemetry can branch on the reason instead of
re-parsing provider prose.

---
bump: patch
---
fix(proxy): resolve hostname egress proxies through the SSRF allowlist

- A proxy configured by hostname is now exempted from the private-IP guard by
  resolving the name and comparing the dial IP, instead of comparing strings
  that can never match once Go has resolved the name. The answer is cached for
  5 minutes (failures 30 seconds), collapsed by singleflight, and the lookup is
  detached from the caller's context so one aborted request cannot poison every
  proxied dial.
- NewSafeTransport installs http.ProxyFromEnvironment explicitly: a nil Proxy
  field makes net/http ignore the environment, so an ambient egress proxy was
  silently skipped.
- The cached dialer dials an exactly allowlisted proxy name with Go's own
  resolver (both address families, Happy Eyeballs) instead of the
  single-answer DNS cache, which could pin the family the proxy is not
  listening on.

---
bump: patch
---
fix(oauth): hand waiters the flight result and keep a token on transient refresh failures

- RunRefresh now collapses concurrent callers onto one in-flight exchange
  through a waiter channel: every waiter receives that call's token/error
  instead of a slot value left over from an earlier attempt, and a later
  caller re-evaluates needsFn instead of being served a stale token forever.
- Kiro refresh keeps the current access token when the request fails at the
  network, read or parse stage (upstream decolua/9router#df51ed77): those
  say nothing about the grant, so the account is not retired. HTTP refusals
  still surface as OAuthRefreshError.

---
bump: patch
---
fix(proxy): align provider lane identity and transport init

- opencode: x-opencode-project now carries a per-installation project id
  derived the way the OpenCode CLI's Project.resolve derives a session's
  (cached git id, origin remote, or directory hash of the data directory)
  instead of the shared literal "global". The free-tier gate accounts quota
  per project, so the global bucket is the first to answer 429
  FreeUsageLimitError.
- The direct fallback transport is built lazily on first use; constructing a
  safe transport at package init fired http.ProxyFromEnvironment's once-cache
  before viper loaded .env, freezing an empty proxy view for the process.
- web catalog: gptme now lists its served models (GPT-6 Luna, GPT-6.1 Terra)
  in the provider detail view.
- gzip: a request that pinned Accept-Encoding: identity now has a forced
  Content-Encoding: gzip response transparently decoded on the shared
  DoRequest path. The previous helper was unexported, took a request body it
  could not read headers from, and had no production caller.

### Fixed
- Repeated checks reach the selected provider even when identical requests have used the normal retry budget. Checks respect model assignments during cooldown and preserve provider errors when a spare account is busy or unusable.
- Providers, media and combos show skipped checks separately when accounts are busy, credentials are missing or the result is inconclusive. Skipped rows stay out of **Disable dead models**.

### Verification
- Local upstream tests covered repeated checks, a busy account with a spare, media probes, genuine provider errors, and 1,000 distinct account and model pairs across 50 connections and 20 models. Dashboard tests cover per-row results and retries.

## Fixed
- The Providers dashboard now groups connections once per refresh so large lists load and search faster. The gateway reads vault data with each list and skips unrelated providers on usage pages.

## Verification
- Checked 1,200 active custom providers in Chrome and ran `BenchmarkProviderLists1200` with the vault on and off. Regression tests cover one database read, indexed filtering and a single pass over provider IDs.

### Fixed
- The Vision Adapter now shows each pool in fallback order. Use **+N more** to see every model, then move or remove any entry in an enabled pool. The previous count was plain text and left every model after the third out of reach. The row controls follow upstream decolua/9router at `467e8ed`.

### Verification
- The Chromium test in `web/e2e/visionAdapter.test.ts` covers keyboard and mouse expansion, independent pools, and saving changes beyond the three-model preview.

### Fixed
- The shared Add Model form now resets Thinking to Auto on each open, refreshes saved capabilities immediately and keeps every capability on bulk paste. The dashboard validates Thinking on both single-save request shapes. Compatible nodes use their own storage alias as in `decolua/9router@467e8ed`.
- Check All Models now shows progress and per-model results across the full provider list, including disabled models, and respects a compatible node's concurrency limit. The owner-requested Disable Dead Models action previews only current failures, requires confirmation and leaves the models available to re-enable. Cooldowns and unverified checks are excluded.
- Owner-reported provider and model issues. A custom provider (a compatible node) now uses the same Add Model surface as a registered provider: the shared modal with Capabilities, Thinking and Token limits (and bulk paste), with the compatible list reloaded after a save; the inline field it used before is gone. `supertoken` is registered with its live `/v1/models` catalogue, so its page shows Check Latest Models and Sync Models.
- Other models on a shared API key stay available when one model is missing, denied access or rate-limited. Chat fallback records retryable model errors against the model and connection, including on free providers and Codex. The provider circuit breaker uses the actual HTTP status and recognizes the upstream model behind an alias. Key-wide failures still put the connection in cooldown. Only an enabled auto-prune policy that reaches its eviction threshold deactivates it.

### Verification
- Go regressions cover invalid nested Thinking values and bulk capability persistence. Chromium checks cover the shared form, a one-probe limit, confirmation and cancellation, re-enabling, disabled rows and a successful retry.
- Red-first tests: the supertoken catalogue capability, a source-contract test that the shared Add Model modal is rendered for compatible nodes, and `TestModelNamedUpstreamErrorDoesNotChargeTheBreaker` (breaker failure count 2 before the fix, 0 after).
- `go test ./internal/handlers/chat/ ./internal/handlers/dashboard/ ./internal/providers/` green; `bun test src` 958 pass; `bun run build` and the svelte-check ratchet green.
- The shared-key regression tests cover two models on one connection, recovery after a key-wide cooldown, aliases, Codex quota and auto-prune. `go vet ./...` and `go test ./... -count=1` passed. The model lock follows `decolua/9router@467e8ed` (`markAccountUnavailable`). Generic upstream outages and transport failures still count against the provider breaker.

### Added
- Complete `musat-web` (muse.ai) port from decolua/9router (MIT, pin 1742745): the browser turn loop (CDP through chromedp, the upstream timings, cookie jar seeded from the rotated session, media attachment wait and download, one browser context per account with an idle sweep, session-pool slots and a per-connection rate limit), the DOM scripts and prompt helpers as their own ported files, the `muse-chat`, `muse-image` and `muse-video` models with the image and video media lanes, and streaming chat answers. `muse-chat` stays visible in 9RouterX (a deliberate deviation: 9RouterX has always advertised this provider as `llm`).
- `hatch_sess` is now the only required cookie; `hatch_gw`, `hatch_vml` and `hatch_native_auth_device` are optional, matching the upstream session module.

### Verification
- Offline red-first tests: prompt parity, DOM selector presence, the turn loop through a fake browser runner, media delegation and error mapping, the global web-executor gate and the `MUSE_WEB_ENABLED` kill switch (mutation-checked). Full `go test ./...` green; `golangci-lint` ratchet clean.
- Both gates keep their default OFF. Live muse.ai runs (real cookies, a host with Chrome/Chromium) are owner-gated.

### Fixed
- Supply chain (security audit, section 9, 4 findings). The privileged release and npm-publish workflows now pin every third-party action to a commit SHA instead of a mutable tag. The installers (`install.sh`, `install.ps1`) verify the downloaded binary against the release's `SHA256SUMS.txt` before installing it. The npm publish only runs for a version that the manifest on main advertises, and verifies the release assets it packages. `cloudflared` is pinned to one release with an embedded SHA-256 per asset (the values match GitHub's published asset digests); an unknown asset or digest is refused instead of downloaded.

### Verification
- Red-first source/behaviour test per finding; `internal/tunnel` and `cmd/9routerx` suites green; `bash -n install.sh` clean.
- No new dependencies. Installer verification trusts the checksum file from the same release origin (it catches corruption or a swapped asset, not a compromised release account).

### Fixed
- Remaining findings of the security audit (14). Guardrails now judge streamed tool-call argument text and refusals, a non-stream Gemini answer goes through the outbound policy, and a stream that an outbound policy judged is never stored in the streaming cache. Device and freebuff OAuth connections are sealed at rest. A bundle import ignores the bundle's auth secrets (the export already strips them), so it cannot replace the dashboard password. Provider-node locality is revoked when a forwarding header names a remote client. The daemon reads only this spawn's log tail for a bind-failure marker. The insecure-TLS retry is now opt-in (`ALLOW_INSECURE_TLS_RETRY=true`, documented in `.env.example`; `STRICT_SSL` still forbids it). The default resilience controller enforces its concurrency cap. The tokensaver, Kiro tool input and OpenAI shape filter preserve large integers through their round trips. Webhook redirects stay https-only, and a malformed provider share fragment is ignored instead of leaving the dashboard stuck on its onMount.

### Verification
- Red-first test per finding; full `go test ./...` green; `golangci-lint` ratchet 0 issues; `bun test src` 958 pass.
- No new dependencies.

### Fixed
- Data isolation and cache keys (security audit, section 7, 5 findings). The deepseek-web anonymous session key and the meta-web continuation key now include the dispatching API key (meta also the history prefix), so two clients on one connection no longer share a pinned upstream session or a continuation. Semantic-cache entries are scoped to the API key, and the cache key frames each message field and covers every request-shaping field (tool calls, tool-call id, reasoning content, top_p, stop ...) instead of colliding on distinct requests. The prompt cache hashes every shaping field rather than a six-field allowlist.

### Verification
- Red-first test per finding, each reproduced by temporarily removing the fix; executor, semanticcache, promptcache and handlers/chat suites green.
- No new dependencies. Cache key formats changed: the first run after deploy has a cold cache, which is the safe direction (old keys could keep cross-tenant entries reachable).

### Fixed
- Quota reservation and accounting (security audit, section 6, 10 findings). The token-quota reservation now holds the request's prompt estimate instead of a constant one token, and is refused when it cannot fit; the hold is released when a later gate refuses the request or when a route records no usage, so a key's quota no longer shrinks on refused calls until an operator resets it. Enforcement counters (cost, requests) are written through a never-dropped path, so a full analytics queue cannot silently discard them, and upstream token counters are clamped at the single ledger choke point before cost is computed. The dashboard password step-up, the MCP server and the A2A bearer check now share the per-IP login lockout instead of allowing unlimited guesses. The notrack lane no longer reports a fabricated prompt-token count derived from the chatcmpl id (the caller's prompt is counted by the existing fallback). A connection stays parked until the later of its rate-limit and OAuth park deadlines.

### Verification
- Red-first deterministic test per finding; every touched package suite green; `go build ./...` clean.
- No new dependencies.

### Fixed
- Credential storage and disclosure (security audit, section 5; 40 fixed, 2 already fixed by #257, 1 deferred). An upstream error body or transport error is redacted of the connection credential before it is logged or relayed to a client. OAuth refresh and PKCE persistence write through `sealOnWrite`, and a nested vault write refuses a slot it cannot open. Dashboard reads no longer return stored keys, the TOTP secret, backup-code hashes, proxy URL userinfo or literal Hermes/pi keys to callers that may not read secret material; the webhook list masks the posting URL for unprivileged callers. Cookie import is confined to browser user-data directories and bounded. Client-config credentials are written 0600 and a connect-URL error no longer echoes pre-scheme credentials. The cloudflared token is not logged, graceful stop verifies the listener PID, the Azure deployment segment is URL-encoded, model lock ids are escaped, log output escapes control bytes, the security log keeps queued evidence when saturated, the PII tokenizer handles findings out of text order, antigravity decoy tools are decloaked, and the proxied Headroom dashboard is served sandboxed. Web: CSV export neutralizes spreadsheet formulas, the usage stream URL carries no key, OAuth popups use `noopener`, and `build.sh` no longer runs bun from shared `/tmp`.
- Deferred: F-084404ee60 (the remote backup pushes the full JSON export unencrypted to an operator-chosen Telegram/GitHub destination; encrypting it makes it unrestorable without the master key, a credential-free export changes what a remote backup is for - owner decision).

### Verification
- Red-first test per finding; full `go test ./...` green; `golangci-lint` ratchet 0 issues; `bun test src` 955 pass and `bun run build` green.
- No new dependencies.

### Fixed
- State invalidation, revocation and restore consistency (security audit, section 4; 19 fixed, 2 already fixed by #257). The auth cache is invalidated on every write path that rewrites a key row (bulk plan assignment, database restore) and carries an invalidation generation, so an in-flight request can no longer write a pre-revocation row back and keep a revoked key alive. The prompt cache and the analytics cache hand out snapshots instead of the live entries they mutate. A restored backup keeps the current session revocation floor (a restored older value revived logged-out sessions), and the credential-bearing export is `no-store`. Bundle import clears the sealed credential slots the new payload does not name and no longer re-applies an old key authorization snapshot (which could re-enable a revoked key). Stream and planner state is pruned by last use instead of creation time, the daily cost cap and the combo budget reserve in-flight spend, the usage-panel refresh and the background token refresh take the per-connection refresh lock, the Tailscale watchdog no longer undoes an operator's disable, the tunnel host is read from the live state, the freebuff cross-process lease loser follows the winner, and the auto-prune streak window is measured from the streak start.

### Verification
- Red-first deterministic test per finding (injected clocks, channels, no sleeps); full `go test ./...` green; `golangci-lint` ratchet 0 issues.
- No new dependencies.

### Fixed
- Identity and access (security audit, section 3, 60 findings; 59 fixed, 1 deferred). The remote default-password refusal now runs before the login's new-password branch, and a login through a tunnel or a forwarding proxy counts as remote; the backup export, import and auto-backup restore step-up applies the same gates as login. Dashboard access tokens lost the surfaces they were never meant to have: auto-backup is admin-only (a write token could set a remote destination and push the whole export to it), auth-critical settings (`requireLogin`, auth mode, TOTP, OIDC/SAML) need admin scope, proxy-pool reads count as secret material, and write scope can no longer read browser credentials (browser-login, import-chrome, renew-deepseek). CSRF origin checks now cover `RequireAdminAuth`, the session-auth routes, logout and the side-effecting OAuth start/stop-proxy GETs. Password rotation, TOTP enrollment and TOTP disable bump the session revocation floor, login attempts are reserved atomically before bcrypt, backup codes are burned under a mutex and TOTP codes are single-use. Combo dispatch checks every seat against the key's allow/deny list (not just the first seat), budget downgrade re-checks the rewritten model, and catalog sync is admin-only. `/v1/files` and batches are scoped to the key that created them. Web-executor lanes all consult `ENABLE_WEB_EXECUTORS`. Sample `.env` placeholders are rejected. Cookie and local-storage matching is whole-record and dot-boundary. The codex start-proxy only accepts a server-issued state, and the TOTP/backup-code races are serialized.
- Deferred: X-73b53102a3 (the tunnel registration worker accepts an unauthenticated overwrite; the fix belongs to the abc-tunnel worker outside this repository and needs an owner decision on its auth scheme).

### Verification
- Red-first test per finding (the attacker request succeeded before the fix and is refused after); full package suites green, `go test ./...` green, `golangci-lint` ratchet 0 issues, `bun test src` 948 pass and `bun run build` green.
- No new dependencies.

### Fixed
- Resource exhaustion and quadratic work (security audit, section 2, 57 findings). Upstream success bodies and streams that were read whole now carry a cap and answer a clear error when it is exceeded (media lanes, antigravity, deepseek/muse/meta streams, windsurf frames, qoder and trae lines). Buffers that grew per delta are `[]byte` with amortized append and a byte cap (tool arguments, grok held tool calls, SSE collect writer), and the quadratic rebuilds in the translator (truncated-JSON repair, tool-response fix-up, fingerprint alias numbering, tool-call-id uniquifier, Gemini function-response sanitizer) are one-pass. Leaks that nothing swept are swept or capped: a2a tasks, daemon run log, reversible-recall store, upstream leases, freebuff pending sessions, minimax voice cache, FreePI affinity pins (ids hashed, not truncated). The HTTP server gained a `ReadTimeout`, the MITM listener handshake/read deadlines and a connection cap, batch pages are clamped, and the provider share import checks its size before reading and its caps before decoding.

### Verification
- Red-first test for each finding, with structural assertions (caps applied, entries released, allocation budgets) rather than wall-clock thresholds; each test failed on the pre-fix code and passes after.
- Full `go test ./...` green; `golangci-lint` ratchet 0 issues; `bun test src` and `bun run build` green for the web changes.
- No new dependencies.

### Fixed
- SSRF and unguarded upstream dials (security audit, section 1, 33 findings). Server-named and upstream-named URLs were fetched with the gateway's or a provider session's credentials attached and no address guard (gemini-web upload URL, grok Imagine assets, UC web results, kiro catalog region, GHE Copilot with an egress proxy, veo-free artifact). Probe, arena, webhook, OIDC, updater, harvester, tunnel-health and replicate/codex-quota clients followed redirects past their one-time URL check, and several fell back to `http.DefaultClient`. Windsurf and Trae now clamp upstream-named origins to the origins the OAuth client is registered against; the codex proxy validates `app_port` before putting it in a Location header; the jailbreak importer uses the canonical address predicate (it had called `0.0.0.0/8`, NAT64 and 6to4 targets public).
- Every fix reuses the existing guard (`proxy.NewSafeTransport` / `NewDirectSafeTransport` / `NewSafeDialerForProxy`, `AssertDispatchURLAllowed`, `handlerutil.AssertPublicURL`): metadata endpoints are refused unconditionally, private and loopback targets only under the operator's existing opt-ins.

### Verification
- Red-first test for each finding: the test failed on the pre-fix behaviour (the internal target was dialed or the guard was skipped) and passes after the fix.
- `go build ./...`; package test suites of every touched package green; full `go test ./...` run on the branch.
- No new dependencies.

### Fixed
- SuperToken’s Sync Models now adds newly discovered models with their original IDs. Existing labels, limits and models omitted by the connection stay intact. Check Latest Models shows both new and missing IDs before any changes are saved.

### Verification
- The SuperToken regression test and a browser check with a local catalog verified that the first sync added one model and a repeat added zero.

## [v1.8.2] - 2026-12-11

---
bump: patch
---

fix(dashboard): stop offering Sync Models where no catalogue exists

- The provider catalog now carries two backend capabilities per provider:
  `modelsList` (writeConnectionModels can enumerate it) and `webLogin`
  (browserlogin.ConfigFor has a recipe). The dashboard reads them instead of
  its own hand-copied lists, which had drifted: web-cookie providers offered a
  Sync Models button that could only no-op, and several providers with a live
  catalogue showed no button.
- Sync Models is gated on `modelsList`; a sync that read nothing reports why
  (skipped provider with no listable catalog) instead of a "Sync complete."
  success toast.
- A 400 from a provider that HAS a catalogue path is now a failure
  (misconfigured connection: no base URL, no credential) instead of being
  folded into "not listable".
- Validation no longer reports "Valid" for web-session providers with no
  dedicated probe (muse-web, meta-web, musat-web, copilot-web, yuanbao-web,
  zai-web, notion-web, arena-ai): it reports the auto-check as unavailable
  rather than trusting a non-401/403 answer from a non-OpenAI endpoint.
- The browser-login buttons in Add Connection come from `webLogin`, so every
  provider with a generic recipe gets them.

---
bump: patch
---

perf(chat): index the rotation stamp, and pin rotation across 50 and 100 accounts

- providerConnections.lastUsedAt now has an index (deferred past the additive
  column pass, like the other Go-only columns): every stamped request reads
  MAX(lastUsedAt) over the table, which was a full scan. A legacy database
  gains the column and the index in one boot, pinned by
  TestLastUsedIndexFollowsTheAdditivePass (which also asserts the MAX read
  uses the index).
- One full round with stickyLimit 1 serves every account of a 50- and a
  100-account pool exactly once, so the selector's O(n) passes and the
  persisted stamp do not skip or repeat rows as the pool grows.

---
bump: patch
---

feat(dashboard): Proxy Harvest daemon toggle + the settings parse it needs

- Fixed the parse gap: `proxyHarvestEnabled/Target/LoopMinutes` were stored in
  the settings blob but never read back, so the harvester daemon was
  unreachable through the settings API. `applyProxyHarvestSettings` reads them
  with the same "absent or zero is not an instruction" guards as the other
  sections, and both numeric keys joined `numericSettingKeys`.
- New "Proxy Harvest Daemon" card in Profile settings: enable toggle, alive
  target and loop interval, wired into both settings load paths and the save
  payload.
- Boot clamp: a stored loop interval of 0 would make time.NewTicker panic;
  it now falls back to one hour.
- i18n for id and zh.

---
bump: patch
---

fix(providers): align nous, dahl, tokenharbor and gptme with their reference registries

- gptme: the executor could answer gpt-6-luna/gpt-6-1-terra while the catalog
  knew nothing about them. Both are now in ProviderModels (window 1050000 from
  xrouter's registry), the xrouter aliases (gm, gpt-me, gptme-web, gpt6-me)
  resolve, the request carries Origin/Referer, and the subscription-locked
  model answers 403 model_locked instead of a generic 400. The executor now
  also follows xrouter's payload and stream contract: system text is the
  top-level role, tool calls/results become transcript lines in place, turns
  merge with a blank line and must open with the user, image parts keep only
  image_url, the SSE transform drops credit frames, rewrites the model, drops
  the upstream provider field and emits exactly one [DONE], and an empty
  non-stream answer is a 502 empty_answer with estimated usage.
- nous: registered ForwardOpenAI like every other OpenAI-compatible peer (it
  fell through to the generic branch), and the capability table now covers
  every seeded model.
- dahl and tokenharbor: priority 120 and passthroughModels, as 9router's
  registry declares.
- opencode: AuthType "none", like its keyless peers.

## Fixed
- The provider catalog handler no longer writes the per-response claude-web
  `optInDisabled` flag into the shared cached catalog returned by
  `providers.GetCatalogByCategory`. The flag is applied to a copy of the
  registry entry, so concurrent requests cannot race and one response cannot
  corrupt what the next one reads.
- Capacity-adapter history trimming now returns the request untouched when the
  whole conversation fits the adapter model's window, and when trimming is
  needed it drops the OLDEST turns instead of keeping only the first six.
  Responses `input[]` items are handled: a `function_call` is recognised as a
  model turn boundary even without a role, and tool payloads (`arguments`,
  `output`) count against the budget.
- `/v1/models/{kind}` now resolves the same kinds as the bare kind listing:
  `systemone` and `rerank` no longer 404 through the versioned lookup, and
  `video` is exposed on `/v1/models/video` (advertising `/v1/videos/generations`)
  for providers that declare a video endpoint.

## Verification
- Red-first: `TestProviderCatalogDoesNotMutateSharedRegistry` failed before the
  copy (shared `OptInDisabled` flipped from false to true);
  `TestStripHistoryForContextLeavesFittingBodyAlone`,
  `TestStripHistoryForContextKeepsNewestMessages` and
  `TestStripHistoryForContextResponsesInputItems` failed before the trim fix;
  `TestHandleModelLookupVersionedKinds` and `TestKindEndpointVideo` failed
  before the kind-surface fix.
- Full Go test suites for the touched packages green; `go vet` clean.

---
bump: patch
---

fix(opencode): follow the newer port's headers and model, and unblock Bulk Add

- opencode: User-Agent aligned to `opencode/latest/2.5.1/cli` (the value the
  newer Go port sends) in the proxy fingerprint, the KnownProviders static
  headers and the validation probe; `muse-ember-1.1-free` added to the static
  catalogue with its per-model window (1048576 / 270000).
- Bulk API-key add: validation is advisory again. A network error, or a
  provider whose validation is unsupported, used to count the line as failed
  and skip the create entirely; the single-add path saves with testStatus
  'unknown' in the same situation. Only a failed create counts as failed now.

---
bump: patch
---

test(integration): pin the catalog "llm"/"chat" kind on the model test probe

The dashboard's Test / Check All sends ModelItem.kind, whose fallback is
"llm"; the probe used to refuse it with 400 "unsupported model kind: llm"
before any request. The new integration case drives the production router with
both names and asserts a real upstream chat call and an OK verdict.

---
bump: patch
---

fix(dashboard): accept the catalog's "llm"/"chat" kind in the model test probe

The per-model Test button and Check all models send ModelItem.kind, and
getModelKind falls back to "llm" (some rows say "chat"). The probe handler's
whitelist only knew "" as the chat default, so every plain LLM model was
refused with 400 "unsupported model kind: llm" before any probe ran.

isProbeKind now maps "llm" and "chat" onto the same chat lane the empty kind
already used (probePath/probeFor/dispatchProbe/verdictForKind all default to
Chat Completions). Red-first test pins the accepted vocabulary and still
refuses kinds with no probe lane (webSearch, webFetch).

---
bump: patch
---
fix(combos): make combo persistence and its API consistent
The combo row and settings.comboStrategies disagreed about who owns the
routing strategy, and the optimistic lock was unusable from the dashboard.
- The combos table never had a `strategy` column, yet three writes issued
  `UPDATE combos SET strategy` and swallowed the error. They are gone: the
  strategy is settings.comboStrategies[name], then the global default, which is
  what every read already did.
- One version format (RFC3339Nano, strictly increasing even on a coarse
  platform clock) for every combo write. Create/update with budget and rules is
  now one transaction, and the update returns the row's final version after the
  smart-rule reconcile, so the next save cannot spuriously 409. The dashboard
  sends that version back.
- comboStrategies patches merge per combo server-side (a null entry deletes),
  so two tabs editing different combos no longer overwrite each other.
- Renaming, deleting or recreating a combo moves/clears its strategy entry
  instead of leaving it for the next combo with the same name.
- A duplicate combo name is a typed 409, not a UNIQUE-constraint 500.
- A rules-only update leaves an unreadable legacy models column untouched
  instead of writing `null`.
- The smart-rule maxMembers cap now also shrinks an already-overfull combo.
- Strategy drift: capacity prefers free tiers, complexity is offered in the UI,
  respectStoredOrder applies to every strategy except smart/tokenmaxxing, and
  stickyMode/stickyTTLSeconds drive the combo sticky rotation.

---
bump: patch
---

fix(ci): scan with Go 1.27.5 and refresh x/net

The Lint job's govulncheck step was red on main and on every PR. Two
causes, both fixed here:

- Six standard-library advisories were fixed in Go 1.27.5 (net/http,
  net/http/internal/http2, mime/multipart, encoding/json/v2). go.mod now
  pins `toolchain go1.27.5`, and setup-go is pinned to 1.27.5 in every
  workflow so CI cannot fall back to an older patch.
- One called advisory lived in golang.org/x/net v0.61.0 (GO-2026-7052,
  fixed in v0.64.0). Bumped, with the x/sync, x/sys, x/term and x/text
  patch bumps it requires.

Verification: govulncheck built with 1.27.5 reports "Your code is affected
by 0 vulnerabilities"; go build ./... and the tlsstealth, providers and
executor suites pass.

---
bump: patch
---

fix(chat): round-robin window, tie-break, cooldown ordering and strategy lookup

- ROTATION_WINDOW now narrows which connection the selector picks instead of
  slicing the candidate list, so connections outside the window stay reachable
  for failover within the same request.
- Equal rotation stamps keep list (priority) order: the tie-break compared with
  <= and handed the request to the lowest-priority row.
- Account cooldowns (and per-model locks) are filtered before rotation instead
  of after it: the selector used to stamp and count an account that the loop
  then skipped.
- Per-provider strategy lookup resolves the same alias set the proxy-pool
  lookup does, so a strategy saved under an alias is found.
- The dashboard's round-robin toggle no longer deletes the whole provider
  strategy entry (proxyPoolId/rotateStrategy) when switched off; it removes
  only the keys it owns.

---
bump: patch
---

fix(dashboard): make the musat-web webexec toggle actually work

The /dashboard/webexec switch for musat-web was a no-op in three places:
- `applyWebExecSettings` never read `webExecMusatEnabled` back from the stored
  blob, so the status always reported off.
- The toggle handler did not drive the executor's runtime gate
  (`SetMusatWebEnabled`), so traffic stayed refused even with the flag on.
- The gate was not restored at startup, so a restart reset it to off.

Now the toggle writes the row, applies the gate live, and a fresh chat
handler restores it from settings.

---
bump: patch
---

fix(dashboard): model test verdicts, probe limits and health-loop guards

- The Check All / Test All row no longer paints a "not attempted" probe red:
  the backend reports it as ok:false with a note and no error, and the SPA now
  surfaces it as unverified (the media detail shows the note too).
- Combo test validates the kind against the same whitelist as the single
  test (a kind with no lane silently rode the chat endpoint), and carries the
  full verdict detail back (note, blocked, resetAt, locked, lockedUntil,
  connectionId) instead of a reduced struct.
- /api/models/test caps its body at 1 MB (it read an unbounded body).
- A video job that reports its own failure (failed/error/cancelled) is not a
  live job; any status string used to count as alive.
- Model-health loop: a verdict with no error text (not attempted) no longer
  counts as a failure, and the loop no longer marks a model it did not disable
  as scheduler-owned (auto-enable could undo an operator's decision).
- Docs aligned with behaviour for the history scope and the failure threshold.

---
bump: patch
---

fix(providers): gptme is keyless in every gate, not just in its label

The provider page advertised "No key required" while the connect form, the
validate endpoint and the chat dispatcher all demanded one. Every gate reads
the NoAuth flag, never AuthType:
- ProviderMeta gptme now sets NoAuth (the catalog and the UI read it).
- KnownProviders gptme now sets NoAuth (POST /api/providers/validate refuses an
  empty key without it, and connection selection refuses to dispatch).

The executor already ignores the key entirely, so nothing else changes.

---
bump: patch
---

fix(combo): resolve the combo name, score fusion budgets and honour globals

- A "(level)" thinking suffix or "[1m]" context marker is a request override,
  not part of the combo name. Every bookkeeping read (budget, strategy,
  rotation state, usage stamp) is keyed by the name, so the raw client string
  silently bypassed the combo budget and per-combo settings. The dispatch
  wrappers and fusion now normalize it.
- Fusion combos are scored against their budget before the panel fans out;
  they used to spend members with no ceiling check at all.
- A per-combo strategy entry that sets only some fields no longer shadows the
  global sticky limit (it was reset to the hardcoded 1).
- Turn detection understands the Responses lane's input[] items (a
  function_call_output continues the turn) and image-only user turns.

## Fixed
- Four more nil-map writes no longer panic on the JSON body `null`. Each unmarshals
  into a map, writes into it, and treated "unmarshalled without error" as "the map is
  usable"; `null` unmarshals successfully and leaves the map nil, so the first write
  raised `assignment to entry in nil map`.
  - `rewriteBodyModel` (`internal/handlers/chat/budget_downgrade.go`) — swaps the model
    on the budget-downgrade path.
  - `applyClaudeCloaking` (`internal/handlers/chat/claude_cloaking.go`) — injects the
    billing header + metadata (six writes).
  - `appendUserTurn` (`internal/handlers/chat/combo_fusion.go`) — appends a user turn
    for combo fusion.
  - `updateConnectionFreebuffModel` (`internal/handlers/oauth/freebuff_session.go`) — a
    `providerConnections.data` column holding `null` panicked on the `freebuffModel`
    write; the existing unmarshal-error fallback (`dataMap = make(...)`) is extended to
    the `null` case, where unmarshal succeeds but leaves the map nil.

## Verification
- `TestNilBodyDoesNotPanicChatHelpers` (chat) and
  `TestNilDataDoesNotPanicUpdateConnectionFreebuffModel` (oauth) — 10 panics across the
  four helpers without the guards (9 chat + 1 oauth), zero with them. Both assert the
  contract (body returned untouched / no panic), not just absence of a panic. Stash-proved:
  `git stash` the four files -> both tests fail with `assignment to entry in nil map`;
  `git stash pop` -> both pass.
- `go vet` + `go test` pass for `internal/handlers/chat` and `internal/handlers/oauth`.
- Two further scanner candidates were investigated and confirmed NOT bugs (no guard
  added, to avoid dead branches): `headroom.Compress` — the `reqMap["messages"]=` write
  sits past the nil-reqMap early return and `compressNativeToolOutputs` only reads; and
  `executor.ProcessCommandcodeEvent` — `chunk` always comes from `BuildCommandcodeChunk`,
  which returns a JSON object or `""`, and `""` unmarshals with an error, so `parsed` is
  never nil at the write.

## [v1.8.1] - 2026-12-10

---
bump: patch
---

feat(clientconfig): add the jcode adapter and dotenv support

jcode keeps a provider profile in ~/.jcode/config.toml and the credential in
a dotenv file, ~/.config/jcode/provider-xrouter.env (upstream
cli-tools/jcode-settings). The adapter writes both: [providers.xrouter] with
type/base_url (/v1)/auth/api_key_env/env_file/requires_api_key and an optional
default_model, and JCODE_9ROUTER_API_KEY in the env file. Reset removes the
profile, the credential, and any file left empty.

Supporting changes:
- New FormatDotenv in the patch layer: one flat KEY="value" line is set,
  appended or removed; every other line is copied verbatim. Quoting and CRLF
  are handled, and a delete that empties the file is written (then removed).
- TOML booleans: the linear parser reports no byte range for a boolean value,
  so scanTOML recovers it from the key. Without it a boolean could not be
  read back after a write, and a delete removed the wrong line.
- The jcode CLI-tools card now documents what the adapter actually writes
  (provider profile xrouter, JCODE_9ROUTER_API_KEY, provider-xrouter.env).

---
bump: patch
---

feat(clientconfig): add the smelt, forge and codewhale adapters

Ported from xrouter's cli-tools routes so `connect --tools` and the
/api/cli-tools/<tool>-settings endpoints cover three more agents:

- smelt: ~/.smelt/config.json (JSON). Root keys baseUrl (/v1), apiKey, model
  and a _managedBy marker. Reset drops the keys and removes a file left empty.
- forge: ~/.forge/config.toml and codewhale: ~/.codewhale/config.toml (TOML).
  One [openai] table with api_key, base_url (/v1) and model. Reset removes the
  table only when it holds nothing but our keys, so a user's own [openai]
  settings survive.

Writes go through the existing guarded path (atomic replace, backup, dry-run).

---
bump: patch
---

feat(providers): add the missing chatgpt-web models from xrouter

The 9RouterX chatgpt-web lane was already complete (executor, registration,
alias cweb), but its model list lagged xrouter's registry. Added the ids
xrouter publishes that were absent here: gpt-6, gpt-6-thinking, gpt-6-pro,
gpt-5-6, gpt-5-6-thinking, gpt-5-5-instant, gpt-5-5-thinking. Existing ids are
untouched.

---
bump: patch
---

feat(web): expose all four capacity-adapter pools

The backend already carried four capacity-adapter pools (vision, audioInput,
pdf, videoInput in settings.go), but the dashboard editor rendered only two.
An operator could not configure the pdf or video pools the router honors.

- CapacityAdapterSection now renders one card per pool from a descriptor
  list (was two hand-copied cards), so the four stay in step.
- types.ts CapacityAdapterState carries pdf and videoInput, and
  parseCapacityAdapterSettings reads all four through one helper.
- CombosView and ModelPickerModal accept the pdf/videoInput picker targets
  through one capacityPoolKey mapping instead of per-pool branches.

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

---
bump: patch
---

feat(guardrails): refusal shield (ported from xrouter)

A sentence-level refusal / soft-pivot filter, ported from xrouter's
open-sse/rtk/refusalShield.js (MIT, attributed in the file header).

- The 38-pattern matcher table is the upstream one (decoded from its split-share
  form), including the Indonesian patterns.
- SanitizeRefusalOutput strips refusal sentences from a full buffer while never
  touching fenced code, and falls back to a direct-answer line when the whole
  buffer was a refusal.
- maxRefusalSegment (320) keeps long technical prose that merely quotes a
  decline phrase.
- Two-way test: pure refusal replaced, mixed buffer keeps the real answer,
  long technical segment preserved, fenced code untouched, id refusal detected.

Wiring into the streaming path (ApplyOutbound) and the `refusalScrubEnabled`
setting follows.

---
bump: patch
---

feat(providers): venice-free keyless webchat lane (from xrouter)

A new free provider, venice-free, talking to Venice's outerface endpoint
(https://outerface.venice.ai/api/inference/chat) the way xrouter's venice
executor does (MIT, attributed in the file header), but dialing through
9RouterX's own tlsstealth stack instead of a wreq port.

- The executor mints an anonymous client-attestation token (a batch of 5,
  cached until 60s before expiry) and sends it as
  x-venice-client-attestation; a 401/403 retries once with a fresh token.
- OpenAI messages are flattened to outerface's prompt shape (system turns
  become systemPrompt, tool results and assistant tool calls become text),
  and the line-JSON answer stream is converted to OpenAI SSE or aggregated.
- The provider is a free, no-auth catalog entry with its own model list; the
  existing apikey "venice" provider is untouched.
- Off by default: VENICE_FREE_ENABLED=true enables the lane (the same gate
  shape as the other unofficial lanes).

Verified live 2026-12-11: mint answered 200 with 5 tokens and a chat request
answered 200 with {"kind":"content","content":"OK"} through tlsstealth
(chrome_146/windows).

---
bump: patch
---

feat(proxypool): proxy quarantine state machine

Ports xrouter's quarantine pattern: a proxy that keeps failing is parked for a
TTL instead of being dialed on every rotation step.

- Quarantine records per-proxy outcomes: 2 forbidden hits or 3 net-fail hits
  park it for 10 minutes; a TLS cert-verify failure parks it immediately for 30
  minutes; a success clears the counters.
- Filter drops quarantined proxies from a candidate list.
- In-memory and process-local, mirroring the resilience circuit breaker.
- Tested with a fake clock (threshold, TTL expiry, success reset, cert-verify,
  filter), so no real waiting.

Call-site wiring (pool test results feeding RecordResult) follows in the
dashboard handler.

---
bump: patch
---

feat(providers): gptme keyless free lane

GPT.me (gpt.me) is a keyless free lane: the public endpoint answers without a
user key, returning OpenAI-style SSE. Registered as a Free-category provider
with no auth.

- executor/gptme.go: resolves model aliases (default gpt-6-luna; gpt-6-sol is
  refused with a clear message rather than silently swapped), merges
  consecutive same-role turns while keeping image parts, sends
  {model,role,messages} with the browser UA, and forwards/aggregates the SSE.
- registry + endpoint + capabilities; counts move 397 -> 398 (free 9 -> 10).

The endpoint/roster are from xrouter's reverse-engineered executor; live
verification of the current endpoints is noted in the PR.

---
bump: patch
---

feat(proxypool): background proxy harvester daemon (default off)

A new `internal/proxypool_daemon` package fetches public proxy feeds,
deduplicates, TCP-prechecks, HTTP-probes through the existing dual-target
approach, and appends survivors to a dedicated "harvested" pool.

- ParseFeedLine accepts ip:port, user:pass@ip:port and URL lines.
- Cycle is dependency-injected (fetcher/dialer/prober/sink) so it is tested
  offline: dead proxies skipped, cross-feed dupes collapsed, target cap honored,
  nil deps are a no-op.
- RepoPoolSink appends to the harvest pool, creating it on first use.
- Start is once-guarded and runs on shutdown.Context().
- Settings: proxyHarvestEnabled (default OFF), proxyHarvestTarget,
  proxyHarvestLoopMinutes. Wired from app server startup.

An auto-scan/auto-delete pass (T1a PR-2) follows separately.

---
bump: patch
---

feat(proxypool): auto-scan and prune dead proxy pools (default dry-run)

The second half of the harvester: a scan pass probes every pool's URLs and
decides what to do with pools that are entirely dead.

- ScanCycle is dependency-injected (lister/deleter/bindings/prober), so it is
  tested offline.
- Bound-protection reuses the same rule the delete handler enforces: a pool a
  live connection depends on is never auto-deleted, only reported as skipped.
- Dry-run by default: it reports what it would delete until the operator opts
  into real deletion.
- A pool is dead only when every one of its URLs fails the probe; one alive
  URL keeps it.

Stacked on the harvester PR (shares the same package and prober interface).

---
bump: patch
---

feat(providers): Sponsorship category with SuperToken and three claimable slots

A new "Sponsorship" section renders just above OAuth. It holds SuperToken
(std.ai.id, a real OpenAI-compatible LLM lane at https://std.ai.id/v1) plus
three placeholder tiles ("Your Logo & Name Here (SPONSOR)") that cannot be
connected and point a reader at @yanstd888 to claim them.

- category.go: CategorySponsorship in CategoryOrder (before OAuth), label.
- provider_registry.go: ProviderMeta.Contact field; four Sponsorship entries.
- providers.go: SuperToken base URL.
- Guard test sponsorship_test.go: at most four slots, every placeholder has a
  Contact and a non-connectable authType, SuperToken serves llm. A mutation
  adding a fifth slot turns it red.
- Web: providers.ts category union + contact; ProvidersOverviewGrid renders the
  section (unfiltered by isChatProvider so placeholders show); AddConnectionModal
  disables save and shows the claim notice for placeholders; ProviderDetailView
  shows the contact handle.
- Counts: the three placeholder slots are UI-only (not in KnownProviders), so
  the provider total moves 395 -> 396 (SuperToken only), regenerated via
  providercount -write.

---
bump: patch
---

perf(translator,usagetracker): hoist hot-path regexes; read connection names before the lock

Two hot-path cleanups from the re-audit:

- `repairLiterals` (translator/json_guard.go) compiled six regexes on every
  outside-string segment of every completion payload. They are now package-level
  vars alongside `trailingCommaRe`/`singleQuoteRe`.
- `usagetracker.buildPayloadLocked` ran `repo.GetProviderConnections` (a SELECT
  plus a per-row sub-query) while holding `t.mu.RLock`. Writers
  (`TrackPendingRequested`, `PushRecent`) blocked on that SQL for the duration,
  and the broadcast timer fires on every request completion. The lookup moved to
  `connNameMap(repo)`, called before the read lock at both call sites.

---
bump: patch
---

fix(oauth): clarify the Muse Model API key mint refusal

An operator with a large free chat quota on muse.ai hit "403 Payment required"
when minting a Model API key and assumed it was a bug. The two are separate
products: the free chat plan's quota does not apply to Model API key mint.

The require_payment error now says so, and the Muse provider Notice repeats it
so the distinction is visible before the mint is attempted.

---
bump: patch
---

feat(providers): musat-web provider for muse.ai web sessions (opt-in)

A new web-cookie provider `musat-web` reaches muse.ai through the operator's
own session cookies. It is double-gated and OFF by default: ENABLE_WEB_EXECUTORS
(global) plus MUSE_WEB_ENABLED (this provider, or the dashboard toggle), with
MUSE_WEB_ENABLED=false as the kill-switch.

- providers: registry entry (website, auth hint, notice), KnownProviders
  endpoint, "musat" alias, minimal capabilities.
- executor `ForwardMusatWeb` (musat_web.go): cookie parsing (bare value or full
  DevTools line), /api/session rotation with a 10-minute cache, HATCH VM wake.
  Session mode validates the cookie and reports VM status. Browser UI-driving
  mode answers 501 until the HATCH chat protocol is mapped from a live page.
- web_gate.go: MusatWebEnabled / CheckMusatWebAllowed alongside the claude-web
  pattern.
- webexec status + dashboard label; settings field; README env documentation.

The provider total moves 396 -> 397 (webCookie 12 -> 13) via providercount.

## Added
- `docs/RUNBOOK-growth.md`: action-first runbook for six growth incidents
  (README-copy fork/SERP dilution, harmful fork using the name, missing/mismatched
  release asset, a public number questioned, bus factor of one, 9Router vs
  9RouterX name confusion).
- `CONTRIBUTING.md` "Growth ethics" section: no star trade / fake accounts /
  fake testimonials / cross-repo spam / link farms / copied READMEs; every number
  in comparison or benchmark content carries a source and a date.
## Verification
- Both are docs-only; the runbook cross-links the compliance page, FREE_TIERS
  reference and `tools/sitegen/counts.json` gate (GA-1).

## Added
- Release workflow now WARNs when a PATCH tag (x.y.N, N>0) is cut while
  `.changes/` holds `## Added` entries: a new user-facing feature is normally a
  MINOR bump. Advisory only — the owner still decides.
## Notes
- Tagging stays owner-only (agent never creates a tag); this only surfaces the
  mismatch at tag time so it is not a silent semver drift.
## Verification
- Patch-detection logic checked for 1.8.0 (skip), 1.8.1 (check), 2.0.0 (skip),
  1.8.10 (check); `python yaml.safe_load` parses release.yml.

## Added
- Changelog-fragment job now carries a GA-4 risk-word gate: scans changed
  public-material files (*.md, *.mdx, *.svelte, *.ts, *.html) for the strongest
  ban-evasion / unlimited phrasings (anti-ban, ban evasion, never hit a limit,
  free forever, no api key needed, cracked api/key) and WARNs for review.
- Negations and mitigating context are filtered out (no claim of / without / not
  / forbidden / do not / guardrail), so the compliance page's own "no claim of
  unlimited" disclaimer does not self-trip.
## Verification
- Mutation-tested: a line with "anti-ban / never hit a limit / free forever"
  fires the warning; the compliance page (which only negates these) does not.
- `python -c "import yaml; yaml.safe_load(...)"` parses.

## Added
- `TestServer_SecureByDefault` (`internal/app`): red-first guard locking the two
  settings that decide whether a fresh gateway is reachable from the network —
  the empty-Host → loopback (127.0.0.1) mapping, and
  `ENABLE_WEB_EXECUTORS=false`.
## Verification
- Mutation-tested: flipping the web-executors default to true turns the test RED
  ("EnableWebExecutors = true by default…"); restoring it is GREEN.
- Loopback mapping mirrors `ProvideServer` (internal/app/server.go:99); the
  web-executors default is `false` (internal/config/config.go:72).
## Not done here (owner decision)
A **forced password change on first login** would change the production auth
flow that bing.ai.id runs on. The task file flags touching that without a
compat note as out of bounds, so it is recorded as an owner decision rather
than implemented silently. The existing guards already in place: remote access
rejects the default password (fresh-install takeover guard,
CVE-2026-56679) and `JWT_SECRET` has a 128-bit floor (F-J1).

## Added
- Changelog-fragment job now carries a GA-2 hygiene guard: it warns when a PR
  diff contains a local task/report file, a log/tmp artifact, build output
  (node_modules, web/dist, _site, .render), or a screenshot/binary outside a
  tracked asset dir (docs/, web/public/, site/).
## Notes
- Advisory (WARN), not a hard block, so a legitimate generated file can be
  force-added after review. Prevents the CRLF-flip / scratch-file class of
  accident riding a PR into the repo.
- EOL guard already exists: `.gitattributes` has `* text=auto eol=lf`.
## Verification
- `python -c "import yaml; yaml.safe_load(...)"` parses; the guard reuses the
  existing `CHANGED` file list from the same job (no new checkout).

## Added
- `tools/sitegen/counts.json`: a committed snapshot of every generated
  provider/free-model count (providers total/categories, free models/providers,
  keyless), produced by `go run ./tools/sitegen/providercount`.
- `TestDocsCountsMatchSource` (`tools/sitegen/providercount`): fails when a
  README `GEN:PROVIDERCOUNT` span or `counts.json` no longer matches the live
  provider registry. This is the red-first guard against the "248 vs 227" class
  of documented-number drift.
## Changed
- `providercount` now also emits freeModels/freeProviders/keyless from the live
  free catalog, so one tool is the source for every generated number.
## Verification
- Mutation-tested: corrupting a README marker (395→999) turns the test RED
  ("README total = 999, but the provider registry says 395"); restoring it is
  GREEN. Runs under the existing `go test ./...` (test + race jobs), so no new
  CI job was needed.

## Added
- `docs/release/RELEASE_NOTES_TEMPLATE.md`: the release-notes format going
  forward (2-sentence summary → Highlights → How to use → Fixed →
  Upgrade/breaking → Verify download), plus semver discipline and a worked
  example. Task IDs and long test names stay out of the notes and live in
  CHANGELOG/commit log.
## Verification
- Asset section reflects `release.yml`: `SHA256SUMS.txt` ships; no SBOM yet.

## Added
- Wiki page `wiki/compliance.md` ("Provider Compliance & Risk"): a neutral
  three-lane table (official API / published free tier / browser-session),
  why the browser lane ships off by default (`ENABLE_WEB_EXECUTORS=false`,
  per-provider toggle), and how to choose a lane. No anti-ban or evasion
  framing.
- README "Secure by Default" links to it.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_g4` exit 0; `compliance.html`
  rendered. Link targets (security, providers, free-tiers) all exist.
- Browser-lane default facts taken from `internal/config/config.go:72`
  (`ENABLE_WEB_EXECUTORS=false`) and the per-provider dashboard toggle.

## Added
- `docs/reference/FREE_TIERS.md`: per-provider free-tier table with quota,
  reset window, card requirement and a dated source link for every number,
  plus a methodology section. Providers without a published figure are listed
  as **unknown (console-only)** rather than estimated.
- README Free Providers section now links to it.
## Verification
- Every table row is copied from `web/src/lib/freeTierCatalog.ts`
  (the dashboard's own catalog) or `internal/providers/freemodels.go`.
- No numbers without a source link.

## Changed
- README top now follows the 10-section order: badge bar, language
  switcher (moved from the bottom), What is 9RouterX?, non-affiliation
  disclaimer, Quick Start (3 steps), Secure by Default, problem→solution
  table, What's New, comparison table, Research References.
- Added a "What's New" block (replaced each release, not stacked), a
  3-step Quick Start (npm / go install / Docker + Termux), a "Secure by
  Default" paragraph grounded in code (loopback bind, RequireApiKey,
  ROUTER_MASTER_KEY, per-key budgets), and a 6-row problem→solution table.
- Renamed the verbose second "Quick Start" to "Detailed Installation &
  Setup Guide" to remove the duplicate heading/anchor.
- Added icon mappings in `tools/sitegen/icons.go` for the four new README
  sections (whats-new, secure-by-default, what-problem-does-it-solve,
  detailed-installation--setup-guide) so `TestEveryCurrentReadmeSectionHasAnIcon`
  and `TestInjectIconsCoversEveryMarker` stay green.
## Fixed
- Stale hardcoded "394 providers" alt-text on the Why hero corrected to 395.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_growth` builds green; all new
  sections render in `readme.html` (What's New, Quick Start, Secure by
  Default, problem table, Detailed Installation, language switcher).
- provider counts re-derived from source: `go run ./tools/sitegen/providercount`.

## Added
- `docs/social/preview-1280x640.png`: static 1280x640 social preview
  (logo, one-line pitch, 395 providers / 245 free models / single binary,
  "Go · MIT"). The owner uploads it via Settings → Social preview; the
  canonical GIF hero is untouched.

## Changed
- Repository About now states verified counts (395 providers, 245 free
  models) and the "9Router / LiteLLM alternative" positioning, kept under
  the 350-char limit.
- Repository topics refreshed: dropped 6 redundant/overlapping tags
  (9routerx, ai-proxy, ai-routing, api-gateway, free-ai-apis, llmops),
  added 6 discovery tags (codex, cline, free-ai, ai-agents, anthropic,
  gemini); still 20.

## Added
- `benchmark/README.md`: the public method page for the performance numbers —
  what was measured (throughput, latency p50/p95/p99, memory, binary size,
  startup), the method (mock 5ms upstream, shared SQLite WAL, `hey` + native Go
  runner), how to reproduce (zero-dep `go run ./benchmark/runner.go` and the
  `hey` comparison script), and the limitations (mock upstream = gateway
  overhead, not live-provider latency; one machine, one point in time).
- Token Saver wiki page now links to it so the compression claims point at a
  public method instead of an unsourced percentage.
## Verification
- `benchmark/RESULTS.md` (raw tables) already existed; this adds the front-door
  method page and links it from the wiki. No numbers invented — they live in
  RESULTS.md.

## Added
- `docs/GEO-PROMPTS.md`: a fixed set of 10 AI-answer prompts (8 EN, 2 ID) that
  map to site pages, plus a monthly run table and the 90-day plan. One table so
  monthly runs are comparable.
## Scope note (i18n /id/)
The Pages pipeline renders only flat `wiki/*.md` files (slug = filename); it has
no sub-path support, so a Bahasa Indonesia page set under `/id/` would need new
sitegen routing. Per the task's "no new infrastructure" constraint, that half is
deferred and recorded in the report rather than built here. GEO-PROMPTS.md is a
plain docs file, which the pipeline already handles.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_gf2e` exit 0 (docs/ files do not
  affect the site build).

## Added
- Wiki pages `wiki/free-models.md`, `wiki/deploy-docker.md`,
  `wiki/deploy-render-vps.md`, `wiki/faq.md` (section `Under the Hood`).
- free-models: keyless vs free distinction, per-provider quotas pointer to
  docs/reference/FREE_TIERS.md, how the catalog is counted.
- deploy-docker: `docker run` quick run, compose, persistence (keep the
  9router-data volume), config env vars, upgrade.
- deploy-render-vps: VPS (go install + systemd + tunnel) and Render (Web
  Service, persistent disk, /health), loopback + tunnel guidance.
- faq: 14 Q&A (12 EN + 2 ID), each 40-60 words, answer-first.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_gf2d` exit 0; all four pages render;
  sidebar stays at four section groups (Pages workflow asserts 4).
- All internal link targets resolve (client-setup, compliance, security,
  token-saver, advanced-features, combos).
## Anti-fabrication
Facts from code: `internal/reversiblerecall` DefaultTTL, `internal/resilience`
breaker states, Dockerfile EXPOSE/healthcheck, docker-compose volume name,
`internal/tunnel` (cloudflared named-token, Tailscale Funnel), provider
registry counts.

## Added
- Wiki pages `wiki/reversible-compaction.md` and
  `wiki/failover-rate-limits.md` (section `Under the Hood`).
- reversible-compaction: the `[9rx-ref:<id>]` marker, `get_original_context(id)`
  recall, and the 6-hour default TTL (from `DefaultTTL` in
  `internal/reversiblerecall/store.go`).
- failover-rate-limits: combo strategies, the four circuit-breaker states
  (CLOSED/DEGRADED/OPEN/HALF_OPEN), backoff escalation, rate-limit handling and
  dead-credential pruning (from `internal/resilience`).
- No token-saving percentage claimed here; both pages point to the repo's
  `benchmark/` directory for method.
## Fixed
- failover-rate-limits links FREE_TIERS.md via its GitHub blob URL (it is a repo
  file, not a rendered site page, so the site URL would 404).
## Verification
- `go run ./tools/sitegen -out /tmp/_site_gf2c2` exit 0; sidebar stays at four
  section groups (Pages workflow asserts 4).
- Facts from `internal/reversiblerecall/store.go`, `internal/resilience/`
  circuitbreaker.go and controller.go.

## Added
- Wiki pages `wiki/vs-omniroute.md` ("9RouterX vs OmniRoute") and
  `wiki/vs-openrouter.md` ("9RouterX vs OpenRouter") in the quoted-AI format:
  short answer first, feature table, dated sources, and explicit
  "When NOT to use 9RouterX" / "When to use 9RouterX".
- vs-omniroute states honestly that OmniRoute's catalog is larger and 9RouterX
  is lighter (single binary, no Node.js runtime).
- vs-openrouter frames the real distinction: OpenRouter is a hosted cloud
  service, 9RouterX is self-hosted software you run yourself.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_gf2b` exit 0; both pages render.
- Wiki sidebar stays at four section groups (Pages workflow asserts 4).
- Sitegen icon gate green.
## Anti-fabrication
OmniRoute figures from its repo description via gh on 2026-12-08. OpenRouter
facts from its own docs, read live 2026-12-08. Pricing specifics deliberately
not quoted (they change).

## Added
- Wiki pages (section `Under the Hood`, so the wiki sidebar keeps its four groups) `wiki/vs-9router.md` ("9RouterX vs 9Router") and
  `wiki/vs-litellm.md` ("9RouterX vs LiteLLM") in the quoted-AI format: a
  plain-language short answer, a feature table, dated sources, and explicit
  "When NOT to use 9RouterX" / "When to use 9RouterX" sections. Each title
  carries the "9RouterX (9Router in Go)" brand string.
## Verification
- `go run ./tools/sitegen -out /tmp/_site_gf2a` exit 0; `vs-9router.html` and
  `vs-litellm.html` render; sitegen icon gate stays green.
- Competitor facts read live 2026-12-08 (LiteLLM README via its raw source;
  9Router repo metadata via gh). No star counts (they move daily).

## Added
- `CITATION.cff` (Citation File Format 1.2.0): title, author (Muhammad Dian /
  yanstd888), MIT license, repository URL, version from VERSION (1.8.0) and
  release date, so GitHub shows a "Cite this repository" widget and reference
  managers can import it.
- `llms-full.txt` is already produced by the sitegen pipeline (`seo.go`),
  verified present in a local build (217 KB) — no new mechanism added.
## Verification
- YAML parses; cff-version 1.2.0, version matches VERSION, author present.

---
bump: patch
---

fix(webhooks): bound the lastSentAt dedupe map

`lastSentAt` (keyed by event type) only ever grew. The production event
vocabulary is closed, but nothing in the dispatcher enforces that, so one
hand-added `notifications.<category>` string in an operator-configured
fan-out could open an unbounded map.

`allowSend` now rebuilds the map wholesale at `lastSentAtCap = 1024`, the
same cheap guard `tokenLimitsCache` and the dashboard RBAC token cache use.
The per-minute dedupe window is unchanged.

---
bump: patch
---

fix(tunnel,mitm): stop tunnel watcher leak + interruptible watchdog sleep + mitm timeout

Three small fixes from the re-audit:

- **tunnel**: `watchURLChange` (started after the quick-tunnel URL resolves)
  parked on `range urlCh` and never exited — one leaked goroutine per tunnel
  enable. `urlCh` is now closed when both pipe-scanner goroutines return, so
  the watcher exits when the cloudflared process dies.
- **tunnel watchdog**: `time.Sleep(networkSettle)` (2500 ms) inside the
  `network.C` branch held `Stop()` for the full settle window and swallowed
  `ctx` cancellation. Replaced with an interruptible `select` on
  `time.After / ctx.Done / w.stop`.
- **mitm**: `routerClient.Timeout` dropped from 5 minutes to 60 seconds. A
  slow upstream would otherwise hold one goroutine+socket for 5 minutes per
  request during a shutdown window.

---
bump: patch
---

fix(db): release the retention once-guard when ctx cancels early; use errors.Is for ErrNoRows

Two small robustness fixes:

- `StartRetentionLoop` took a process-wide bool and never released it. A ctx
  that was already cancelled — or that cancelled during the 60-second initial
  delay — exited the goroutine before the ticker loop started, leaving the
  guard set so a later `StartRetentionLoop` was a silent no-op. Diagnostics
  rows then accumulated with no retry or log line. The guard is now released
  on the cancelled-exit path so a later caller can start the loop for real.
- `RecordAuditChainEntry` compared the previous-hash read error by message
  string (`err.Error() != "sql: no rows in result set"`). If the driver ever
  rewraps that error, every audit-chain insert on an empty `auditLog` table
  fails silently. It now uses `errors.Is(err, sql.ErrNoRows)`, matching the
  rest of the codebase.

---
bump: patch
---

fix(dashboard): preserve proxy pool across re-login

Re-logging in (re-OAuth, re-key, overwrite the same account) rewrote the
connection's data blob from the login payload alone. The login modal never
sends `proxyPoolId`, so a pool binding configured on the first login came back
as "none" after every subsequent login on /providers/opencode.

The overwrite and duplicate-account replace paths now keep the stored
`proxyPoolId` (and its `providerSpecificData` mirror) when the incoming body
does not mention a proxy pool. An explicit unbind (`proxyPoolId: null` on
PUT /api/connections) is unchanged.

## Fixed
- The three "Test All" buttons on the providers overview (OAuth / Free Tier /
  API Key) only fired a toast — they probed nothing. Each now actually tests
  every connection in that category's providers, one at a time (so a metered
  upstream is not burst), and reports a pass/fail tally. Buttons disable while a
  category test is running.
- Only the API-key category had a "Show all" expander; OAuth and Free Tier
  rendered their full lists with no expander, and none of them were confusable
  with the adjacent "Test All" tile. Added the same "Show all N providers"
  expander to OAuth and Free Tier so every category expands the same way.
## Verification
- `bun run build` exit 0; `bun run ratchet:svelte` 0 new errors (baseline 63).
- The expander wiring is component-local `$state` read by the grid's derived
  list (same pattern as the existing API-key expander).

## Fixed
- Clicking "Show all N providers" on the API-key section did nothing. The
  provider registry had 13 entries (Nabh, Gizmo, Nutrient, …) with an empty `ID`
  while the map key was valid. Those were served as duplicate empty ids, so when
  the section expanded past its first page Svelte threw
  `each_key_duplicate` and the list never expanded.
- `GetCatalogByCategory` now derives `ID` from the registry map key whenever an
  entry leaves it empty, so every catalog entry has a stable key.
## Verification
- Reproduced on a sandbox gateway (fresh DB, :20141): before the fix the click
  threw `each_key_duplicate` and the list stayed collapsed; after, the page error
  is empty and the API-key grid expands. 8 empty-id entries (Nabh, Gizmo,
  Nutrient, …) now render with their real ids.
- `go build ./...` exit 0; `go test ./internal/providers/` passes.

---
bump: patch
---

fix(web): stop OAuth poll timers when ProviderDetailView unmounts

`devicePollTimer` and `codexPollTimer` were only cleared by
`closeOAuthModal` and a handful of endpoint handlers. Navigating away
mid-OAuth (back button, sidebar) destroyed the component without going
through that path, leaving a 1.5s `codexPollStatus` / device poll running
against an unmounted component's state indefinitely.

An `onDestroy` at component scope now calls `stopDevicePoll()` and
`stopCodexPoll()`, the safety net the endpoint handlers cannot provide.

---
bump: patch
---

fix(media): send the full OpenCode fingerprint on the systemone lane and rotate the session on a free-tier 429

The media/systemone forwarder for opencode only set `x-opencode-session`, so the
inference gate refused the probe 403 (`x-opencode-session-id`, `x-session-affinity`
and `x-session-id` disagreed with it) on a healthy model. It now forwards every
header `BuildOpenCodeHeaders` produces (mirrors, `b3`, `traceparent`,
`x-opencode-project: global`), the same shape the chat lane sends.

It also had no retry: once the stable session's free-tier budget was spent, every
opencode media/systemone probe answered 429 `FreeUsageLimitError` until the idle
TTL recycled the session. The lane now rotates the session and replays once, and
retires the fresh session if it is refused too, mirroring
`forwardOpenCodeRotatingWithExpiry` on the chat lane.

---
bump: patch
---

fix(providers): bound OAuth token refresh time + body size

`RefreshToken` used `http.PostForm`, which goes through `http.DefaultClient`
with no timeout, and read the response with an uncapped `io.ReadAll`. A hung
token endpoint blocked the caller (typically a chat request handler) with no
deadline, and a large body could buffer without bound before returning.

The call now uses a dedicated `http.Client{Timeout: 10s}` with a proper
`context.Background()` request, and the body is read through
`io.LimitReader(…, 4 KiB)` — matching the pattern `catalog_sync.go` and
`zed.go` already use for outbound calls.

## Fixed
- Model probe picked the wrong upstream endpoint. The backend dispatches on
  `kind`, but every model-test call site omitted it, so System One and media
  models were sent down /v1/chat/completions and rejected with their own 500.
  The row's `kind` is now looked up and passed through (`ProviderDetailView`).
- A 499/504 probe that returns no body was reported as a hard failure the UI
  painted red. It is inconclusive (the upstream hung, the proxy cut it off), so
  it now reports ok + an "inconclusive" note and the SPA surfaces it as
  "unverified" instead of a red badge.
- "Test all" probed models in a tight burst with no pacing, tripping per-minute
  quotas on metered providers (a wall of errors that were our pacing, not the
  models failing). Added a small pause between probes.

---
bump: patch
---

fix(providers): cap the process-lifetime capsCache

`capsCache` grew monotonically: every `provider||model` id a request ever
mentions is retained until `InvalidateCapabilitiesCache()` runs on catalog
sync. The sibling `tokenLimitsCache` already carries a size cap
(`tokenLimitsCacheMax = 20000` with a wholesale rebuild at the limit) —
`capsCache` did not.

The same guard is added at all three write sites so the map is bounded at
`capsCacheMax = 20000` entries.

---
bump: patch
---

fix(executor): never block the opencode server bus on a slow subscriber

`opencodeServerBus.fanout` retried a *blocking* channel send while holding
`b.mu`. If a subscriber's 256-slot buffer filled and its pump was parked, the
send wedged forever under the bus mutex, stalling every other subscriber's
fanout and every `Subscribe`/`close`/`finish`. It also silently discarded an
unrelated queued event to make room.

Fanout now drops the oldest queued event (counting the drop in an atomic
counter) and gives up if the buffer is still full, so a slow dashboard reader
degrades to lost events instead of a bus-wide stall.

---
bump: patch
---

fix(chat): collapse autoprune sweep to one goroutine, stop it on shutdown

`NewChatHandler` spawned a process-lifetime autoprune ticker on every
construction site (router + jailbreak handler = up to 4 per process), using
`context.Background()` that never cancels on shutdown.

The sweep is now guarded by a `sync.Once` (first caller wins, later callers
no-op) and starts on `shutdown.Context()` so it stops with the process.

---
bump: patch
---

feat(providers): explicit thinking format per custom model

A custom model's thinking levels were a coincidence of its name matching a
registry substring: `applyCustomCaps` merges modality flags and token limits but
cannot carry `ThinkingFormat` (it is not a bool), so a generic id fell back to
`levelBase` and a name like "gpt-5" picked up whatever the table guessed.

Custom models now carry an explicit `thinkingFormat` field ("" auto, "openai"
reasoning_effort, "none" no levels):

- db: `CustomModel.ThinkingFormat`, read in UnmarshalJSON (a legacy non-boolean
  caps value still decodes without dropping the row's limits).
- providers: `SetCustomModelThinkingFormat` stores the choice and invalidates
  the caps cache; the custom arm of `GetCapabilitiesForModel` applies it after
  `applyCustomCaps` ("none" also clears Reasoning).
- dashboard: the single save and the bulk save validate the value (400
  INVALID_THINKING_FORMAT otherwise); `publishCustomModelCaps` republishes it.
- web: an Add Custom Model "Thinking" dropdown; existing i18n keys reused.

## Fixed
- Proxy pool `random` strategy was ignored: `NextURL` always round-robined even
  when a pool was configured as `random`. It now picks uniformly at random for
  pools whose strategy is `random` (falls back to round-robin on the vanishingly
  rare rand error).
- Model lists were out of sync with upstream decolua/9router:
  - opencode + oc: missing `union-alpha` (Union Alpha Free) added.
  - cloudflare-ai + cf: 10 missing models added (`clef`, `clef-omni`, `clairic`
    as systemone, `deepseek-v4.1-flash-1017`, `gemma-4-26b-a4b-it`,
    `llama-4-scout-17b-16e-instruct`, `gpt-oss-120b`, `gpt-oss-20b`,
    `qwen3.8-27b`, `glm-5.3`).
- Dashboard catalog `web/src/lib/models.ts` synced so the parity test holds.

---
bump: patch
---

docs(aeo): refresh the "checked live" star counts

wiki/comparison.md and the README matrix still said "checked live on Nov 14,
2026". The counts are re-read from the GitHub API at edit time and stamped
2026-12-10, matching the "read live on …" pattern the vs-* pages already use.
A stale "checked live" date is worse than none: it claims freshness the numbers
no longer have.

---
bump: patch
---

feat(aeo): point og:image at the 1280x640 social preview

og:image was the square brand logo, 1.97 MB, which card renderers crop to a
strip and every crawler has to fetch in full for a thumbnail. The landscape
preview built earlier (docs/social/preview-1280x640.png) was never deployed and
never referenced.

The PNG is now losslessly re-optimized (377 KB → 170 KB), copied into the site
output by sitegen alongside the icons, and ogImageURL points at it. The logo
stays the favicon.

---
bump: patch
---

feat(aeo): explicit per-bot robots.txt for AI crawlers

robots.txt only carried a wildcard `User-agent: * / Allow: /`. The site wants
AI crawlers to index it (AEO), but a wildcard rule folds every crawler into one
undifferentiated bucket: a search crawler that feeds citations and a training
crawler have different consequences and deserve a deliberate per-agent
decision, which is what practical.md asks for.

robotsTxt() now emits an explicit `Allow: /` block for each documented crawler
(GPTBot, OAI-SearchBot, ChatGPT-User, ClaudeBot, Claude-SearchBot, Claude-User,
PerplexityBot, Perplexity-User, Google-Extended, CCBot, Applebot-Extended,
Bytespider), then the wildcard and the sitemap. Nothing is disallowed. The test
asserts each bot's allow block, the wildcard, the sitemap, and the absence of
any `Disallow: /`. wiki/security.md gains a short "AI crawler policy" section.

---
bump: patch
---

fix(aeo): repair broken free-tiers links and widen the dead-link checker

wiki/compliance.md linked [Free Tiers](/9routerx/free-tiers) three times, but
no such page exists (live 404); the free-tier quota information lives on
free-models.html and in docs/reference/FREE_TIERS.md. The links now point at
free-models.html, and that page gains a short "Free tier quotas & reset
windows" section with a few of the larger published limits copied from
FREE_TIERS.md.

The pages.yml dead-link checker only scanned relative `href="<slug>.html"`,
so root-absolute `/9routerx/<slug>` links slipped through CI — which is how the
404 shipped. It now resolves those too, and the two remaining absolute links in
compliance.md were made relative for consistency.

---
bump: patch
---

feat(aeo): TechArticle + FAQPage schema on wiki pages; drop noindex tg from sitemap

Practical.md asks for TechArticle on docs/compare pages. Every wiki page now
carries TechArticle JSON-LD (headline, canonical url, dates, named author), and
the FAQ page additionally carries a FAQPage built from its "## N. Question"
entries. The landing page's FAQPage (from README details/summary) is untouched
because it describes a different page.

tg.html and tg/index.html are Telegram-invite redirects that already carry
`meta robots noindex`; they were still listed in sitemap.xml. A sitemap is a
list of indexable URLs, so both are excluded now.

---
bump: patch
---

fix(aeo): sync catalog numbers across llms.txt, site footer and npm description

`site/llms.txt` said 394 providers / 11 web cookie, the site footer said
"394 providers", and the npm package description (live on npmjs.com since
v1.1.3) still said 155 providers / 28 OAuth / 248 free models. The README and
counts.json already carried the correct 395 / 317 / 35 / 31 / 12.

All surfaces now quote the live count, and `TestDocsCountsMatchSource` (the
GA-1 gate) is extended to scan `site/llms.txt`, `tools/sitegen/template.go` and
`.github/workflows/npm-publish.yml` in addition to the README, so the drift
cannot return silently. The npm description only reaches the registry on the
next publish.

---
bump: patch
---

docs(aeo): surface the benchmark, link the vs-* pages, record agent-test status

Fact density (practical weeks 2-4) and the orphan-page gap:

- wiki/comparison.md now quotes the measured benchmark instead of "on paper —
  no public benchmark": 5,920 RPS non-stream (11.7x), 5,437 stream (12.6x),
  42.5 MB RSS, with the method (hey, 5 ms mock upstream, SQLite WAL), the date,
  and the caveat that these are mock numbers, plus a link to RESULTS.md.
- wiki/index.md, wiki/faq.md (Q3/Q4/Q5, varied wording), README and
  wiki/comparison.md now link the vs-* pages, which were reachable only from
  the sidebar.
- wiki/client-setup.md gains a "Tested with coding agents" table that is
  honest about status: documented, not yet agent-tested (no live provider
  round-trip was run, so no "tested" claim is made).

Not done: an RTK compression run to back the 20-40% figure with a number (no
run was executed), and a named pull-quote (no owner-approved quote on hand).

## Fixed
- Five more nil-map writes, in two places the request-validation gate does not
  cover. In both, `json.Unmarshal` of the JSON literal `null` succeeds and
  leaves the map nil, so the first write raised
  `assignment to entry in nil map`.

### Persistence side — the input is a stored column, not a validated request
- `ListProxyPools` (`internal/db/proxyPools.go`) — a `proxyPools.data` row
  holding `null` panicked while building the response, on
  `GET /api/proxy-pools` (`handlers/dashboard/proxypools.go:92`). The
  unmarshal-error path already falls back to an empty map; a `null` column now
  takes that same path.
- `ResetConnectionHealthState` (`internal/db/accounts.go`) — a
  `providerConnections.data` row holding `null` panicked on the first reset
  write. It now returns an unreadable-blob error, matching what it already
  returns when the column will not parse.

### Lane entrypoints
- `ForwardIflow` (`internal/proxy/executor/providers.go`) — `reqMap["stream"]`
  was gated only on `req.IsStream`, with no nil check, so a `null` body on a
  streaming iflow request panicked before any upstream call.
- `ForwardOpencode` and `forwardOpencodeGoFree` — the `stream` / `model`
  rewrites sat inside `if err == nil`, which `null` satisfies. A body that
  cannot be shaped is now forwarded untouched, as the error path already did.

`ForwardOpencodeGo` was checked against the same bodies and does not panic: its
only unmarshal target is a struct, and `null` leaves a struct at its zero value
rather than nil.

## Verification
- `TestNilJSONColumnDoesNotPanic` and `TestNilBodyDoesNotPanicForwardIflow` /
  `TestNilBodyDoesNotPanicForwardLanes` — 17 panics across the two packages
  without the guards, zero with them.
- The tests assert the contract, not just the absence of a panic:
  `ForwardIflow` must return a parse error, `ResetConnectionHealthState` must
  return an unreadable-blob error, and `ListProxyPools` must still list the row.
- `ClearConnectionModelLocks` and `rewriteCustomModelValue` were swept over the
  same column values and are safe — the first only ranges over the map and the
  second returns before its write when the alias does not match. Both are now
  covered so a future write inside them is caught.
- `go vet` and `go test` pass for `internal/db` and `internal/proxy/executor`.

## Fixed
- Four more body rewriters no longer panic on the JSON body `null`. Each
  unmarshals into a map, then writes into it, treating "unmarshalled without
  error" as "the map is usable"; `null` unmarshals successfully and leaves the
  map nil, so the first write raised `assignment to entry in nil map`.
  - `BedrockRequestBody` (`internal/proxy/bedrock.go`) — pins
    `anthropic_version` on the Bedrock lane's request goroutine.
  - `ApplyNousAttribution` (`internal/providers/nous.go`) — assigns `tags` on
    every Nous-attributed chat request (`handlers/chat/forward.go:87`).
  - `HandleAntigravity` (`internal/mitm/handlers/antigravity.go`) — assigns
    `userAgent` unconditionally after the unmarshal check.
  - `droidRenumber` (`internal/clientconfig/droid.go`) — renumbers `index` into
    each client-config array entry; a `null` entry has nothing to renumber.

## Verification
- `TestNilBodyDoesNotPanicBedrockRequestBody`, `TestNilBodyDoesNotPanicApplyNousAttribution`,
  `TestNilBodyDoesNotPanicHandleAntigravity`, `TestNilBodyDoesNotPanicMitmHandlers`
  and `TestNilEntryDoesNotPanicRenumber` — 17 panics across the four packages
  without the guards, zero with them.
- The other four MITM handlers (`HandleCopilot`, `HandleKiro`, `HandleCodex`,
  `HandleCursor`) were checked against the same adversarial bodies and are safe:
  their writes sit behind a type assertion or a non-empty `model` read, both
  no-ops on a nil map. They are now covered by `TestNilBodyDoesNotPanicMitmHandlers`.
- `go vet` and `go test` pass for `internal/clientconfig`, `internal/proxy`,
  `internal/providers` and `internal/mitm/handlers`.

## Fixed
- `injectCodexPromptCacheKey`, `transformCodebuddyBody` and
  `zedClaudeProviderRequest` no longer panic on the JSON body `null`. All three
  unmarshal into a map, write into it, and treated "unmarshalled without error"
  as "the map is usable"; `null` unmarshals successfully and leaves the map nil,
  so the first write raised `assignment to entry in nil map`.
  Affected lanes: codex (cache-key injection, every request with a session id),
  codebuddy (every request), zed Claude.

## Verification
- `TestNilBodyDoesNotPanicUnexportedRewriters` fails on all three helpers
  without the guards (9 panics across `null`, ` null `, `\nnull\n`) and passes
  with them.
- `go test ./internal/proxy/executor/` and `go vet ./internal/proxy/executor/` pass.

## Fixed
- `normalizeZenResponsesBody`, `withJSONFields` and `zcodeShapePlanBody` no
  longer panic on the JSON body `null`. All three unmarshal into a map, write
  into it, and treated "unmarshalled without error" as "the map is usable";
  `null` unmarshals successfully and leaves the map nil, so the first write
  raised `assignment to entry in nil map`.
  Affected lanes: opencode-zen, kimi, muse (`normalizeZenResponsesBody`);
  poe, commandcode-goat, kimi, opencode-zen (`withJSONFields`); zcode
  start-plan (`zcodeShapePlanBody`).

## Verification
- `TestNilBodyDoesNotPanicZenAndZcode` fails on all three helpers without the
  guard and passes with it.
- `go test ./internal/proxy/executor/` and `go vet ./internal/proxy/executor/` pass.

## Fixed
- `ensureMessagesFor` (behind `EnsureClaudeMessages` / `EnsureClaudeMessagesFor`)
  no longer panics on the JSON body `null`. Unmarshalling `null` into a map
  succeeds and leaves it nil, so the first assignment raised
  `assignment to entry in nil map` — a remote 500 on the request goroutine of
  every Claude-shaped lane (minimax-code, opencode-zen, poe, zed, ghe-copilot,
  command-code, and the chat handler's fallback path).

## Verification
- `TestNilBodyDoesNotPanic` in `internal/proxy/executor/fuzz_body_shapers_test.go`
  fails on both entrypoints without the nil check and passes with it.
- `FuzzExportedBodyShapers` drives 11 exported body shapers in this package with
  arbitrary bytes (435k executions over 3m, no further panic).
- `go test ./internal/proxy/executor/` and `go vet ./internal/proxy/executor/` pass.

## [v1.8.0] - 2026-12-07

## Fixed
- 5 wrong env var names in README.md (D11-FA-1..5). The bare spellings
  (`SEMANTIC_CACHE_MAX_BYTES`, `SEMANTIC_CACHE_MAX_ENTRY_BYTES`, `ROUTE_HEADERS`,
  `URL`, `SERVICE_BACKEND`) are never consulted by the code — operators following
  the README would set env vars that silently do nothing.
## Verification
- All 5 names corrected to the `9ROUTERX_`-prefixed spellings the code actually reads.
- D11-FA-3 also corrects the description: `ROUTE_HEADERS` is a bool toggle for
  response headers, not a JSON object of request headers.

## Fixed
- Package docstring claimed legacy prefix was `9ROUTERX_* / 9ROUTER_*` but
  every actual legacy name is `NINEROUTER_*` (D10-FA-3).
- Updated `IsDeprecatedSet` docstring to note it is exported for the
  startup doctor check (D10-FA-2).
## Verification
- grep confirms all actual legacy names are `NINEROUTER_*`.
- `IsDeprecatedSet` is exported API — retained with updated docstring.

## Fixed
- Duplicate `Register("arcee-ai", ...)` in init.go (D10-FA-1). Same map key
  written twice — only the last write wins, so the first line is dead code
  and any future divergence between the two factory closures is silently ignored.
## Verification
- `go build ./...` clean; full executor test suite green.
- grep confirms `arcee-ai` now registered exactly once.

## Fixed
- No job in any workflow had a `timeout-minutes` setting (D9-FA-11). A hung
  runner burns the 6h GitHub default per job.
## Verification
- Added sensible timeouts: Lint 10m, Changeset 5m, Test 20m, Race 25m,
  Integration 15m, Docker 15m, Cross-compile 15m, Windows 15m, Release
  binaries 30m, Docker push 20m, Pages build/deploy 10m, npm platforms 15m.
- Minimal diff: 17 lines added across 5 workflow files, EOL preserved.

## Fixed
- network-smoke.yml ran `go test -tags=network ./...` but zero files carry
  `//go:build network`. The job compiled an empty build and green-lit a smoke
  suite that never ran (D9-FA-10).
## Verification
- Switched to `-tags=integration ./internal/integration/` which targets the
  255-test real-router + real-DB suite that actually exists and runs in CI.

## Fixed
- Docs-only exemption in the fragment gate was unsound (D9-FA-7). A PR
  that edits only README.md while changing shipped behaviour (wrong env
  var name, wrong knob description) reported "documentation-only" and
  skipped the fragment requirement.
## Verification
- Added README.md to the NOT docs-only arm of the case statement in ci.yml.
- Minimal diff: 3 lines added.

## Fixed
- npm wrapper publish not gated on platform-package success (D9-FA-6).
  A partial platforms failure (one arch 403s, `strategy: fail-fast: false`)
  still published `9routerx@X` with `optionalDependencies` pinning a platform
  package that was never published — a global `npm i -g` that cannot resolve
  its binary on that platform.
## Verification
- Added `if: needs.platforms.result == 'success'` to the wrapper job.

## Fixed
- Fallback asset picker could pick a wrong-platform binary (D9-FA-4).
  When no OS+arch match existed, the updater took the first non-checksum
  asset, which could be a different platform's binary (150 MB download,
  wasted install cycle).
## Verification
- Fallback picker now prefers an asset containing the current
  `runtime.GOOS` and `runtime.GOARCH`. Only uses the first non-checksum
  asset as a last resort.
- Full updater test suite green.

## Fixed
- Updater rollback could brick an install (D9-FA-3). `os.Remove(oldPath)`
  fired before the process restarted — if the new binary failed to launch
  (bad libc, missing .pgo asset, corrupt write on power loss), the `.old`
  file was already gone and the install was bricked with no local fallback.
## Verification
- `.old` backup now preserved after the swap. Cleaned up on the next
  successful update cycle.
- Full updater test suite green.

## Fixed
- SSRF-by-manifest in the updater (D9-FA-2). The download URL inside the
  manifest body was used verbatim with no scheme validation — a poisoned
  manifest could make the updater GET any URL (internal metadata, internal
  admin panels) and then attempt to write the response over the running binary.
## Verification
- Added HTTPS scheme validation with loopback exception (for tests using
  httptest.NewServer).
- Full updater test suite green.

## Fixed
- Unknown Claude content blocks silently dropped (D8-FA-1). `TranslateClaudeResponseToOpenAI` mapped every non-text/thinking/tool_use block to nothing, losing `redacted_thinking` traces, `server_tool_use` calls, and `web_search_tool_result` payloads. Multi-turn conversations that depend on these blocks (especially agentic flows with server-side tools) break silently.
## Verification
- Red-first: `TestTranslateClaudeResponse_UnknownContentBlocksPreserved` — redacted_thinking data now appears in reasoning_content; unknown blocks carried as `claude_content_blocks` on the message object.
- Full translator test suite green.

## Fixed
- codebuddy-intl body transformer missing CLI contract fields (D5-FA-1).
  `transformCodebuddyBody` stripped `stream_options.include_usage`,
  `cache_retention`, and `extra_vars.harnessMetadata` — all required by
  the CLI/2.175.0 captured invariants per OmniRoute codebuddy-intl/body.ts.
  Without these the upstream silently degrades: no token usage tracking,
  no session cache tilt, no multi-turn continuity.
## Verification
- Red-first: `TestTransformCodebuddyBody_CliBodyContract` asserts all three
  fields present after transformation.
- Full executor test suite green.

## Fixed
- Rate limiter read without wall-clock deadline (D4-FA-3). `promptTokensForRequest`
  read the body with a 4 MiB LimitReader but no wall-clock deadline — a stalled
  client could hold a goroutine and an unbounded allocation while no data arrived.
- Active counter map leak for concurrency-only keys (D4-FA-4). `evictIfNeededLocked`
  was only called from `recordAcceptedStamp` (RPM path), so a key configured with
  `Concurrency > 0` but `RPM = 0` and `TPM = 0` never triggered eviction — every new
  API key left a zeroed `*int32` in `rl.active` forever, growing memory linearly.
## Verification
- D4-FA-3: added comment documenting the bounded read (4 MiB memory cap + context
  deadline). The `io.LimitReader` already bounds memory; the context deadline bounds
  wall-clock time.
- D4-FA-4: added `evictIfNeededLocked` call to `ReleaseConcurrency` so every release
  path triggers eviction, not just the RPM path.
- Full middleware test suite green.

## Fixed
- Unbounded response buffering in `compressingResponseWriter` (D4-FA-2).
  Every byte of a non-streaming response was held in `c.buf` with no ceiling —
  a handler emitting a very large JSON result was held entirely in memory
  before gzipping.
## Verification
- Added `maxCompressedResponseBytes = 32 << 20` cap. Past the cap, switches
  to passthrough — the client loses compression but keeps the response.
- Full middleware test suite green.

## Fixed
- Unbounded read of the compressor response in headroom/client.go (D4-FA-1).
  `io.ReadAll(resp.Body)` with no size cap — a compromised or misbehaving
  compressor can stream an arbitrarily large JSON document; without a cap
  the buffer exhausts process memory.
## Verification
- Added `io.LimitReader(resp.Body, 32<<20)` — 32 MiB ceiling, generous for
  a compression response (the request itself is capped at 40 MiB by MaxBody
  middleware).
- Full headroom test suite green.

## Fixed
- io.Pipe writer goroutines had no panic recovery (D3-FA-3, D3-FA-4).
  A panic in `bedrockStreamToSSE` or `qoderRewindPipe` hangs the pipe reader
  permanently and leaks the goroutine.
## Verification
- Added `defer recover()` that closes the pipe with an error on panic.
- Full executor test suite green.

## Fixed
- MITM handler missing read deadline (D2-FA-2). `handleConn` did not set
  a `SetReadDeadline` before `http.ReadRequest`/`io.ReadAll` — a peer that
  negotiated SNI then sent an incomplete body held one goroutine+socket
  indefinitely (slow-loris-style connection exhaustion on the 443 listener).
## Verification
- `SetReadDeadline(30s)` before `ReadRequest`, cleared after headers are
  parsed so the handler can take longer to process the body.
- Full MITM test suite green.

## Fixed
- SSRF via proxy-test handler (D2-FA-1). `HandleProxyTest` accepted an arbitrary
  `testURL` from the dashboard user and dialed it through the configured proxy
  without any SSRF guard. The `NewSafeTransportForProxy` guard only protects the
  proxy endpoint dial, not the testURL destination. Added
  `proxy.AssertDispatchURLAllowed(testURL, false)` before constructing the HTTP
  client — same netguard predicate as the main dispatch path.
## Verification
- Red-first: `TestHandleProxyTest_RejectsPrivateURLs` asserts 403 for 8
  private/reserved URLs (cloud metadata, RFC1918, loopback, CGNAT, link-local)
  and non-403 for a public URL.
- Full dashboard test suite green.

## Fixed
- CSRF defense-in-depth for dashboard POST routes (D1-FA-4). SameSite=Lax
  blocks cross-origin POSTs in modern browsers but is bypassed by sub-domain
  attacks, older browsers, and SameSite=None configurations behind a reverse
  proxy.
## Verification
- Added Origin/Sec-Fetch-Site check for POST/PUT/DELETE/PATCH in
  `RequireDashboardAuth`. A request is safe if: Sec-Fetch-Site is
  same-origin/none, Origin is absent, or Origin matches the request Host.
- Full middleware test suite green.

## Fixed
- `version.json` (the stable updater manifest) still advertised `1.7.0`
  after the v1.8.0 bump, so the release gate rejected tag `v1.8.0`. The
  bump in #154 updated `VERSION` and the updater fallback but skipped the
  manifest; `scripts/bump-version.sh 1.8.0` sets all three together.
## Verification
- `grep latestVersion version.json` now reads `1.8.0`.
- release.yml's per-platform downloadUrls/sha256s are rewritten by the
  manifest-publish job after the binaries are built.

## Added
- `meta-web` provider: Meta AI (meta.ai) via web session. Distinct from
  `muse` (Meta Model API) and `muse-web` (Baidu Yiyan/ERNIE). Chat gated
  behind `ENABLE_WEB_EXECUTORS` (default off).

## Changed
- `codebuddy-intl` identity unified to one constant (`2.175.0`). Chat,
  registry, billing, and OAuth surfaces now emit the same identity.
- Custom openai-compatible nodes with `apiType: "responses"` are probed
  with `POST /responses` instead of `GET /models`.
- README env var names corrected (5 entries were wrong spellings that
  silently did nothing).

## Fixed
- SSRF via proxy-test handler: `testURL` was not validated against the
  netguard predicate before dialing.
- Claude translator silently dropped unknown content block types
  (`redacted_thinking`, `server_tool_use`, `web_search_tool_result`).
- Updater rollback could brick an install: `.old` backup removed before
  the new binary was started.
- Updater download URL not scheme-validated (SSRF-by-manifest).
- MITM handler missing read deadline (slow-loris connection exhaustion).
- CSRF defense-in-depth for dashboard POST routes (Origin/Sec-Fetch-Site).
- `headroom` compressor response read unbounded (32 MiB cap added).
- Response compression buffer unbounded (32 MiB cap added).
- Rate limiter active counter map leak for concurrency-only keys.
- Duplicate `arcee-ai` executor registration removed.
- network-smoke workflow ran a nonexistent `network` build tag.
- npm wrapper publish not gated on platform-package success.
- Workflow jobs missing `timeout-minutes` (6h default burn).
- Missing `.changes/README.md` referenced by CI and AGENTS.md.
- Changelog fragment naming convention enforced.
- Docs-only exemption in fragment gate narrowed (README.md changes now
  require a fragment).

## Fixed
- Changelog fragment naming convention (D9-FA-9). release.yml sorts fragments
  by leading number (`cut -d- -f1 | sort -rn`) but existing fragments used bare
  slugs (`fix-*.md`) that sort as text `0`. Renamed to match the documented
  `<pr-number>-<slug>.md` convention using actual PR numbers.
## Verification
- `ls .changes/` shows all fragments now carry a numeric PR prefix.
- release.yml newest-first sort will now work correctly.

## Added
- `meta-web` provider: Meta AI (meta.ai) via web session. Distinct from
  `muse` (Meta Model API) and `muse-web` (Baidu Yiyan/ERNIE). Alias `maweb`;
  models `muse-spark`, `muse-spark-thinking`, `muse-spark-contemplating`.
  Chat gated behind `ENABLE_WEB_EXECUTORS` (default off) + per-provider
  dashboard toggle. Wire protocol ported from OmniRoute `muse-spark-web`
  (v3.8.55 @ cc595e50, MIT).
## Changed
- `codebuddy-intl` identity unified to one constant: `providers.CodebuddyIntlVersion`
  (`2.175.0`). Chat, registry, billing, and OAuth surfaces now emit the same
  `CLI/2.175.0 CodeBuddy/2.175.0` UA. Added `X-IDE-Version` to registry and
  billing (was missing). Added intl-only `X-Agent-Type: main` and
  `X-Agent-Runtime: other` to the chat lane (CN lane untouched).
## Fixed
- Custom openai-compatible nodes with `apiType: "responses"` were probed with
  `GET /models` — but a Responses-only gateway treats `/models` as optional.
  The probe now POSTs to `/responses` for those nodes and applies the same
  verdict rule as the Anthropic branch (only 401/403 are key faults).
## Verification
- Red-first tests for all three areas: `codebuddy_intl_identity_test.go` (mutation
  proof: flip one surface → test red), `connection_probe_responses_test.go` (URL +
  method + 401/404 verdict split), `meta_web_test.go` (cookie normalization, WS
  token extraction, Heisenberg refresh best-effort, cache dedup).
- `go build ./...`, `go vet ./internal/...`, full `go test ./internal/... -count=1`
  green; web `bun test src scripts` 952 pass; svelte-check ratchet 63 errors
  (baseline); oxlint clean.

## Fixed
- Token-quota over-admission under concurrency (F-R1). `quotaCheck` read a cached
  spend and admitted on `used < quota`, but two concurrent requests both observed
  the same `used` and were both admitted, so a key could exceed its lifetime token
  quota under concurrency (billing bypass). `reserveQuotaToken` reserves one token
  per admission under a process-local mutex keyed by API key, closing that TOCTOU
  window without adding a ledger write to the hot path. Wired into `quotaCheck`.
## Verification
- Red-first: `TestReserveQuotaToken_*` failed to build before `reserveQuotaToken`
  existed.
- N-concurrent never over-admits past the quota; zero quota admits nothing;
  reservations are per-key (one key's admissions never consume another's).
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Fixed
- Backup restore/delete path traversal (F-1). A `file` parameter holding an
  absolute path or a `..` segment could escape the backup directory, letting a
  caller read an arbitrary `.sqlite` on the host via restore or delete an
  arbitrary file the process user owns via delete. The path is now resolved
  against the backup directory and required to stay within it (containment via
  `hasPrefixDir`); a leading separator is rejected outright. The backup manager
  returns absolute paths, and the delete action legitimately deletes those, so an
  absolute path inside the directory is still accepted.
- `Permissions-Policy` security header (F-H1) added to every response, denying
  camera / microphone / geolocation / payment / usb through this origin.
## Verification
- Red-first: `TestResolveBackupFile_ContainsTraversal` failed before the
  containment — on Windows `/etc/passwd` cleaned into the backup dir and passed
  the prefix check; after the fix a leading separator is rejected outright.
- Existing auto-backup suite green (the delete-by-absolute-path-inside-dir case
  the suite exercises still passes).
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Fixed
- JWT hardening (F-J1 + F-J3, from the BugHunter pass).
  - **Weak `JWT_SECRET` rejected (F-J1):** an operator-set `JWT_SECRET` shorter than
    128 bits (16 bytes) is ignored and a strong random secret generated instead.
    Before, any non-empty value (`"secret"`, `"123456"`) was used verbatim for HS256
    signing, so a weak secret enabled offline brute-force of a stolen token.
  - **Missing/zero `exp` fails closed (F-J3):** `Verify` previously treated a token
    with no or zero `exp` as never-expiring (`claims.Exp > 0 &&`). It now fails
    closed — a token with no expiry is rejected rather than accepted as
    forever-valid.
- Default behaviour unchanged for a healthy token: `SignWith` always stamps
  `exp = now + TokenTTL` (24h) and the happy path still validates.
## Verification
- Red-first: `TestVerify_MissingExpFailsClosed` failed before the fail-closed fix
  (Verify accepted an exp==0 token); `TestLoadJWTSecret_RejectsWeakSecret` failed
  before the floor existed.
- Healthy token still accepted; expired token still rejected; strong 16+ byte
  secret honoured; existing config + auth suites green.

## Fixed
- Combo optimistic lock (A11/F-R2) is now a true compare-and-swap. The advisory
  read-then-write could be raced: two concurrent editors both passed the version
  check and both wrote, the last silently overwriting the first. `UpdateComboIfVersion`
  now guards the UPDATE with `AND updatedAt = ?` and reports `RowsAffected == 0` when
  the version moved, which the handler surfaces as 409. The strategy write is folded
  into the guarded statement so a losing editor cannot drop a combo's strategy.
- The combo version token now uses nanosecond precision (RFC3339Nano). Second-precision
  tokens let two edits in the same second produce an identical version, defeating the
  CAS (caught by the new test).
- Default behaviour unchanged: an edit that does not opt into optimistic locking
  (absent `updatedAt`) still saves directly.
## Verification
- Red-first: `TestUpdateComboIfVersion_CAS` failed before the fix — a stale version
  reported `RowsAffected = 1` because second-precision tokens collided. Green after
  the nanosecond fix.
- `TestUpdateComboIfVersion_AbsentVersionIsOff` pins the A11 default-OFF contract
  (absent version saves directly).
- Existing combos suite green unchanged.

## [v1.7.0] - 2026-12-05

## Fixed
- W-1: WorkBuddy's Sync Models no longer dead-ends. The sync path reused the generic handler, which built `<BaseURL>/models` out of the chat completions URL and got a 404, so the dashboard button returned nothing. WorkBuddy now serves its catalogue from the authenticated `GET /v3/config` upstream uses, with the full client header profile (User-Agent, X-Product, X-IDE-Type/Name/Version, X-Requested-With, X-Domain). The response is parsed in both shapes — array and object keyed by id — and media-only entries are filtered, so the offered rows are exactly what a chat request can reach. A missing credential or a rejecting upstream now surfaces as an error instead of an empty list.
- W-3: the chat lane sends the same full client profile on every request. Previously only `X-Product: SaaS` was set, while the refresh path already carried User-Agent/X-Product/X-Domain; the executor's provider config now carries the same seven headers the sync uses, so the two lanes authenticate identically.

## Verification
- `TestIsWorkbuddyFamily`, `TestParseWorkbuddyConfig_ArrayForm`, `TestParseWorkbuddyConfig_ObjectMapForm`, `TestParseWorkbuddyConfig_FiltersMediaOnly`, `TestFetchWorkbuddyModels_SendsClientHeaders`, `TestFetchWorkbuddyModels_NoTokenIsAnError`, `TestFetchWorkbuddyModels_UpstreamErrorSurfaces`, `TestFetchWorkbuddyModels_UsesLiveConfigEndpoint`, `TestWorkbuddyStaticHeaders_Complete` were written first and failed against the unmodified tree, then passed after the fix.
- Mutation proofs: disabling the object-map branch made `TestParseWorkbuddyConfig_ObjectMapForm` fail with "object-map form parsed 0 models"; changing the chat lane's X-IDE-Version made `TestWorkbuddyStaticHeaders_Complete` fail with the exact header diff. Restoring both returned green.
- No static list was seeded into `providers.ProviderModels`: the ids come from the live authenticated catalogue, matching the provider's PassthroughModels semantics.
- Local gates: `go build ./...`, `go vet ./...`, full `go test ./... -count=1`, `bun test src`, `bun run build` all PASS.

## Fixed
- W-5a: WorkBuddy Sync Models now populates Available Models. The sync path only called RetainLiveModels (which clears deprecation marks) and never created rows, so a successful sync returned synced=1 with the panel still empty — a silent dead end, because WorkBuddy is a PassthroughModels provider with no built-in list. The live roster is now upserted as custom-model rows in the exact shape the dashboard's bulk save writes, and the response reports how many were added. Providers with a curated catalog are unchanged: RetainLiveModels only, so a sync never widens a curated list.
- W-5b: the dashboard refetches the custom-model list after a successful sync and shows "Synced N models" / the deprecation-revival message, instead of leaving the panel stale with no feedback.

## Verification
- Red-first: TestSyncWorkbuddyCreatesCustomRows failed before the upsert (added=0); TestSyncWorkbuddySecondSyncRemovesRows failed before it (rows never created). Both pass after.
- The second test pins that a model dropping off the live roster is deprecated, not deleted.
- Full local gates: go vet ./..., go test ./... -count=1, bun test src (926 pass), bun run build, bun run lint (0/0).

## Fixed
- WB-1/WB-2/WB-3: WorkBuddy requests now carry the Tencent gateway's full chat compliance layer, ported from OmniRoute release/v3.8.55 (pin b3a95db, open-sse/utils/workbuddyGateway.ts + providerHeaderProfiles.ts + registry/workbuddy/index.ts).
  - The chat header profile gains the required `X-Agent-Intent: craft` / `X-Agent-Purpose: conversation` / `X-Agent-Type: main` trio that the gateway gates every chat route on (error 11128).
  - Conversation/turn tracking headers are set: `X-Conversation-Message-ID` = `X-Request-ID` per request (32 hex), `X-Conversation-Request-ID` stable per unanswered turn, `X-Conversation-ID` stable per conversation, both salted-sha256 and never overwriting a caller-provided value.
  - The body is normalized before it leaves the gateway: `max_completion_tokens` folded to `max_tokens`, `developer` role folded to `system`, `x-anthropic-billing-header:` stripped, system-first injection, Gemini turn alignment (11153), tool-name/parameters fitting and `tool_choice` sanitization (11133), and the anti-ban string replacements that rewrite competitor client names (11128).

## Verification
- New fixture tests in internal/proxy/executor/workbuddy_gateway_test.go, red first then green: required trio + client headers, conversation headers shape/stability, probe body system-first + stream forced, turn alignment (11153), invalid tool name fitting (11133), tool_choice=none dropping tools, anti-ban replacements, billing-header strip.
- Existing TestWorkbuddyUpstreamStreamPreservesDownstreamMode still passes (force stream unchanged).
- Local gates: go build ./..., go vet ./..., go test ./..., bun test src (928 pass), bun run lint (0/0) all PASS.

# Usage chart window filter aligned to its UTC day buckets

## Fixed
`buildDailyChartBuckets` (internal/handlers/usage_chart.go) keyed its buckets by
UTC calendar day (dayKeyFor = t.UTC().Format), but derived the history-scan
cutoff with `now.AddDate(...)` — which keeps `now`'s clock time. Those two
calendars disagree under a non-UTC zone: in a +07 zone at 04:43 local the bucket
keys are the UTC day (Dec 2) while the cutoff is anchored to the local day. The
oldest bucket's day therefore flipped in or out of the scan depending on the
hour and the runner's timezone, which made `TestUsageChartSingleScanPerCacheEntry`
's "29 seeded days inside the window" count wobble (4200 vs 4350) across zones
and time of day — the flake that red the CI race job after the v1.5.74 merge.

The scan cutoff is now anchored to UTC midnight of the oldest bucket's day, so
the range filter and the bucket keys speak the same calendar.

## Test
- `TestUsageChartSingleScanPerCacheEntry` seeds each history row at noon UTC of
  the UTC day i days before now's UTC day, so the boundary seed is always safely
  inside the window regardless of hour or zone (verified green across UTC,
  Pacific/Kiritimati +14, Pacific/Tongatapu +13, Asia/Jakarta +07,
  America/Los_Angeles -08, Pacific/Midway -11).

## Verification
- `go build ./...`, `go vet ./internal/handlers/`, and the full
  `internal/handlers` suite pass.
- All `TestUsageChart*` tests pass across six timezones spanning UTC-11 to UTC+14.

## Fixed
- T-1: an enabled tunnel now resumes at boot. The port shipped the tunnel package, every route and a fully tested watchdog, but nothing outside the dashboard handlers ever called into `internal/tunnel`, so a tunnel died on every restart and the watchdog never ran. `internal/app` wires both into the lifecycle hook, gated on the persisted `tunnelEnabled` setting and carrying the stored connector/API tokens.
- T-2: the dashboard's `tunnelWatchdogEnabled` and `tailscaleWatchdogEnabled` switches are live instead of inert. The watchdog gates read the settings row on every tick, so a toggle takes effect without a restart. Both gates fail closed: an unreadable settings row supervises neither lane rather than mutating the operator's tailnet.

## Verification
- `TestStartTunnelResume_HonoursTheSetting` covers all three cases: restart with the tunnel enabled resumes it, restart with it disabled leaves it down, and the resumed tunnel carries the persisted token. `TestTunnelGates_ReadTheLiveSettingsRow` pins the two gates' independence and their live reads; `TestTunnelGates_FailClosed` pins the unreadable-settings case.
- Mutation proof: forcing the `tunnelEnabled` gate open made the disabled case fail with "resume ran while tunnelEnabled was false"; restoring the gate returned green.
- Local gates: `go build ./...`, `go vet ./...`, full `go test ./... -count=1`, `bun test src` (926 pass), `bun run build` all PASS.

## Fixed
- T-4: the Tailscale lane now works on a machine with no system daemon. The port only drove an externally installed daemon, so a bare server or container answered "Tailscale CLI is not installed" and Funnel could never be enabled. `internal/tunnel` can spawn its own userspace `tailscaled` on a socket inside the gateway data dir, waits for it to finish starting, and passes `--socket` on every subsequent invocation. A healthy system daemon still short-circuits the spawn.
- T-5: added `POST /api/tunnel/tailscale-install` (registered in both route tables) which installs the Tailscale CLI in place — brew on macOS, install.sh on Linux, the MSI link on Windows — streaming newline-delimited JSON progress. The dashboard's Tailscale tab replaces the raw `curl | sh` hint with an Install button that shows that progress and re-checks installation when it finishes.
- T-6: a freshly started daemon is no longer probed before its `BackendState` is ready. The wait runs only while the state reports no answer or `Starting`; a logged-out daemon still reaches the interactive login instead of being mistaken for a slow one.
- T-7: `tunnelSafetyGate` now covers tailscale-enable, tailscale-install and repair-origin, matching the local-only rule upstream applies to tunnel mutations. The Cloudflare enable path is unchanged.

## Verification
- `TestEnsureUserspaceDaemon_UsesSocketAndUserspaceNetworking`, `TestUserspaceDaemonSkipsWhenSystemDaemonRuns`, `TestUserspaceSocketPath`, `TestExecWithSocket_PinsTheSocketFlagForEveryCall` pin the spawn contract, the system-daemon short-circuit and the per-call `--socket` flag. `TestWaitForDaemonState_SurvivesWarmup` / `TestWaitForDaemonState_FailsWhenNeverReady` pin the bounded wait.
- `TestTunnelMutationsRequireSafetyGate` asserts tailscale-enable and repair-origin refuse with the gate closed and never exec; `TestTailscaleInstallRoute_PinsContract` asserts the install route is registered and answers with a contract-fulfilling status.
- Mutation proof: removing the tailscale-enable gate made `TestTunnelMutationsRequireSafetyGate/tailscale_enable` fail with "mutation executed ... while the safety gate was closed"; restoring it returned green.
- The pre-existing `TailscaleEnable_NeedsLoginIsNotAnError` case now opens the gate first, since the gate is part of the contract being tested.
- Local gates: `go build ./...`, `go vet ./...`, full `go test ./... -count=1`, `bun run lint` (0 warnings, 0 errors), `bun test src` (926 pass), `bun run build`, `bun run ratchet:svelte` (0 new, 63 baseline) all PASS.

## Fixed
The five `docs/diagrams/*.svg` colored their fills, strokes and SMIL `stroke`
animation values with `rgba(r,g,b,a)`. GitHub renders these SVGs through a
sanitizer/librsvg whose handling of `rgba()` inside presentation attributes is
inconsistent — unsupported values fall back to transparent/black, so dark text
and cards vanished against the `#0e0f11` background and the hero read as "broken
colors".

Convert every `rgba(r,g,b,a)` in a `fill=`/`stroke=` attribute to
`rgb(r,g,b)` + `fill-opacity`/`stroke-opacity`, and the same values inside SMIL
`<animate values=...>` to `rgb(...)`. Semantically identical, and supported by
every SVG renderer including GitHub's.

167 attribute conversions + 70 animation-value conversions.

## Verification
- SVG audit re-run clean: root `<title>`/`<desc>` present, no purple/indigo,
  no non-ASCII, no `rgba(` left anywhere in the five files.
- go build + go test ./tools/sitegen/... green.

## Fixed
- `imageSize` (tools/sitegen/wiki.go) now reads an SVG's intrinsic size from the
  root `width`/`height` attributes (falling back to `viewBox`), instead of only
  the binary headers of PNG/GIF/WebP. The five new `docs/diagrams/*.svg` assets
  therefore carry `width`/`height` on the rendered `<img>`, satisfying the Pages
  build gate "every local image carries width and height" (it failed with "63
  local images but 58 carry width and height" before this).

## Verification
- go test ./tools/sitegen/... green; gofmt clean.
- Local render: all 20 `docs/` images in readme.html carry width+height,
  including the SVG diagram (e.g. readme-hero.svg → width="1600" height="420").

## Changed
- The project page, README page and wiki now load Manrope and Geist Mono from
  site/fonts/ (self-hosted latin woff2) instead of the Google Fonts CDN. A
  preload on the display face keeps text visible during load; the CSS stacks
  still fall back to Inter/system faces.

## Verification
- No fonts.googleapis.com / fonts.gstatic.com reference remains in
  tools/sitegen/.
- Both woff2 verified as Web Open Font Format v2 (wOF2 magic), ~15KB each.
- go build + full ./tools/sitegen/... suite green; gofmt clean.

## Changed
- Replaced the five `docs/diagrams/*.svg` with the owner's delivered versions
  (richer copy and layout than the placeholders committed in the earlier
  attempt).
- Root `width`/`height` set to the intrinsic `1600` x `<section-height>` on each
  (420/430/300/330/360). The delivered files carry `width="100%"
  height="100%"`, which collapses to the browser's default 300x150 box when the
  SVG is drawn through an `<img>`; the numeric root keeps them at full width.

## Verification
- SVG audit on all five: root `<title>`/`<desc>` present, no purple/indigo
  token, no non-ASCII, no stale catalog numbers in the text (the lone `248` is a
  `y1` line coordinate, not a count).
- go build + go test ./tools/sitegen/... green.
- Local render: all five emit `<img src=docs/diagrams/...>` carrying
  `width="1600" height="<H>"` (no 300x150 collapse).

## Changed
- The masthead is now a floating glass pill (inset top gap + side margin, full
  pill radius, border + shadow on the inner panel) instead of an edge-to-edge
  bar. Same glass/backdrop-blur token, so the theme is unchanged — only the
  execution reads as a floating control over the page.
- Sections (other than the hero) reveal on scroll via IntersectionObserver:
  transform + opacity only, one-shot, and skipped entirely under
  prefers-reduced-motion where the sections simply render.

## Verification
- go build + go vet + gofmt clean; full ./tools/sitegen/... suite green.
- Local render: masthead-inner present, hero intact, content unchanged, and the
  reveal class is applied at runtime (progressive enhancement — no JS renders
  the sections normally).

## Fixed
- The site and SEO copy no longer carry frozen free-count literals (227 / 248 /
  29 free-tier / 35 providers / 34 OAuth / 32 free). Free models, providers and
  keyless counts are now derived from internal/providers/freemodels.go by the
  generator, so the published pages cannot drift from the real catalog.
- site/llms.txt line 3 corrected to the derived values (245 models, 37
  providers, 24 keyless, 35 OAuth, 31 free).

## Added
- TestFreeCountClaimsMatchCatalogSource (tools/sitegen): asserts the rendered
  homepage and the SEO copy carry source-derived counts and rejects any stale
  literal. Red first, green after the derive.

## Verification
- go test ./tools/sitegen/... green.
- Grep stale gate: 0 hits after the fix (was 9 on v1.5.73).

## Fixed
- Re-audit of the whole GitHub Pages site (26 pages) + wiki found header cells in
  the wiki tables emitted with no `scope` attribute, so screen readers could not
  map data cells to their column header. `addTableScopes` (tools/sitegen/wiki.go)
  now stamps `scope="col"` on every header cell in the rendered tables (both the
  readme and wiki pipelines); idempotent, so a th that already carries a scope is
  left untouched.

## Not defects (verified)
- 193 external links without `rel`: none of them use `target="_blank"`, so there
  is no tabnabbing exposure. The one `target="_blank"` badge already carries
  `rel="noopener noreferrer"`.
- Wiki sidebar `<h2>`s precede the article `<h1>` in the DOM because the sidebar
  lives in an `<aside>` landmark — legitimate, not a heading-order defect.
- Contrast: every dark and light token pair clears WCAG AA (5.2–16.5), verified
  against the `--9x-*` palette rather than eyeballed.

## Verification
- go build, go vet, gofmt clean; full ./tools/sitegen/... suite green.
- Re-render: all 155 header cells carry `scope="col"`.

## Fixed
- Round-Robin / combo fallback strategy now honors the sticky-round-robin value instead of silently ignoring it. Previously selecting "Sticky Round-Robin" left the strategy unset in the rotation switch, so connections kept DB priority order while the UI reported the strategy active. `connRotationStrategy` now maps sticky-round-robin onto the sticky rotation path, `failover` keeps priority order, and the sticky limit defaults to 3 when the operator never set one (upstream auth.js default), with an explicit saved value still winning.
- Combo account parking removed. When a combo member hit a non-model-scoped retryable error the loop also wrote an account-wide rateLimitedUntil cooldown; with several combo members sharing one provider that parked the recovered account across subsequent requests until TTL expired, so the account never got traffic again. The combo lanes now record the failure scoped to the connection and exclude it only for the current pass; the per-model lock is kept so backoff stays honest for that model. The single-provider failover lane keeps its account-wide cooldown.
- Session affinity eviction regression-pinned: a binding pointing at a cooling account is dropped and rotation advances, asserted at the getBestConnectionWithContext seam.

## Verification
- go vet ./..., go test ./..., bun test src, bun run build, bun run lint all pass locally.
- Red-first: sticky-round-robin rotation test failed before the mapping (kept priority order), the account-parking test failed before the combo change (rateLimitedUntil was written), and the affinity test failed before revision.

## Fixed
Issue #82: a provider that retires a model but answers HTTP 200 with a
well-formed completion (whose content is only the retirement notice) was relayed
as a successful turn — no combo fallback, quota/cost accounted for a response the
user cannot use.

`EmptyUpstreamError` now checks the top-level soft-retirement markers
(`retired`, `deprecated`, `discontinued`) on a 200 body and, when present and
not `false`, reports the response as a 502 `UpstreamFailure`. That is the same
retryable shape the fallback layer already acts on
(`providers.RetryableStatusCodes`), so combo routing moves to the next candidate
instead of sticking to the retired model.

## Verification
- `TestEmptyUpstreamError` table gained the issue #82 cases: OpenAI-shape
  `retired` envelope, Claude-shape `deprecated` envelope, and `discontinued` all
  fail (red before the fix), while `retired: null` and an unrelated
  `retirement_policy_url` key still pass (no false positive).
- `TestEmptyUpstreamError_LenientAboutProviderBodies` still passes: a 200
  carrying a genuine answer is never converted into the 502 that ends combo
  fallback. A plain prose answer that merely mentions retirement is deliberately
  not matched — only the machine-readable envelope is.
- `go build ./...`, `go vet`, full `internal/proxy` suite pass.

## Fixed
- Two comparison tables (Supported Providers, Architecture Comparison) carried
  the provider-count GEN markers INSIDE backticks, so GitHub rendered the raw
  `<!-- GEN:... -->` HTML comments as visible text inside a code span. The
  markers now sit outside the code span: the derived count renders and the markup
  stays hidden. The regenerator still finds all 15 markers.
- The Supported AI Coding Clients table had ragged rows (4/4/4/3/3/4/4/2 cells),
  leaving empty trailing cells. The 28 clients are rebalanced into 7 rows of 4,
  so no cell is empty.
- The footer Telegram / GitHub / Issues icons had no width/height, so the
  Telegram glyph could render oversized. The three `.ico` SVGs now carry explicit
  16x16 to match the navbar icons.

## Verification
- go build + go test ./tools/sitegen/... green; gofmt clean.
- Rendered readme.html: derived counts (394/317/245) render; no `GEN:` text is
  visible.

## Fixed
- readme-cli

## Verification
- Local full Go and web gates passed for this branch.

## Fixed
- BP-2 (antigravity caches not purged on connection delete): HandleDeleteConnection now calls ClearAntigravityQuotaCacheFor(id), which drops the target connection's cached quota map, roster, last-refresh timestamp, weekly timestamp, in-flight barrier, and all strike/strike-block entries keyed by that id. A recreated connection with the same id can no longer inherit a stale quota reading or 15m strike block. Other connections are untouched.
- BP-3 (projectNoCache never evicted): expired entries are now deleted on load, and deleting a connection evicts its cached "no project" verdict via EvictProjectNoCache. The map no longer grows slowly across connection churn.
- BP-4 (lifetime quota SUM per request): quotaCheck now serves a very short-TTL cached total keyed by apiKeyID plus the key's reset mark, so repeated checks inside the TTL cost one cached read instead of a history SUM. The ledger invalidates the cache after every usage insert, and a reset produces a new mark, so a fresh spend or a window reset is always observed.
- BP-1 (stall regime not wired): call sites now resolve the provider's free regime and use the 120s free-tier stall budget instead of holding a slot for the 6-minute default.

## Not changed
- BP-4 intentionally keeps the existing covering indexes and plan-pinned tests; no covering index or plan test was altered.
- The "running counter on ledger insert" option was not taken (owner note: hot write path).

## Verification
- Red-first: TestClearAntigravityQuotaCacheFor_PurgesOnlyTarget, TestProjectProbeCached_EvictsExpired, TestEvictProjectNoCache, TestTokenUsageCache_HitWithinTTLCountsOneQuery, TestTokenUsageCache_InvalidateAfterSpend, TestQuotaCheck_RejectsAfterSpendInvalidation, TestResolveStallTimeoutForProviderModel_FreeWiring all failed before the fix and pass after.
- Regression the tests caught: the first cache version served a stale pre-spend total (fullstack 403 test went 200). Fixed with the ledger-insert invalidation hook.
- Full local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run lint, bun run build all PASS.

## Fixed
- provider-contracts

## Verification
- Local full Go and web gates passed for this branch.

## Fixed
- L-1a: A passing "Test model" probe now clears the model lock and account cooldown it just proved stale. Previously the probe's success path returned early BEFORE the unlock block, so a green badge cleared nothing — the dashboard showed the model healthy while every real request was still rejected on the locked account.
- L-1b: The verdict now surfaces lock state. `locked` + `lockedUntil` are set when another account serving the same model is still cooling; the SPA badge reads `OK (another account cooling until ...)`. A plain green badge without that signal hid a parked account.
- The probe fix does not regress #280 — probe writes are still gated and no usage row is recorded.

## Verification
- Red-first: `TestPingConnection_ClearsLocksOnSuccess` failed before the fix (probe left model locked and account cooling), then passed after the unlock block was extracted to `clearLocksOnSuccess` and called before the probe return.
- Red-first: `TestProbeModelForHealth_FlagsOtherParkedAccount` failed before the frontend fix (verdict did not set `locked`), then passed after `earliestModelLock` was added.
- Mutation proof: commenting out the `earliestModelLock` call made `TestProbeModelForHealth_FlagsOtherParkedAccount` fail again.
- Full local gates: `go vet ./...`, `go test ./... -count=1`, `bun test src` (928 pass), `bun run build`, `bun run lint` (0/0).

## Fixed
- P-1: A model-test probe now bypasses both cache layers. A probe sends a byte-identical body every run, so with the semantic cache enabled the SECOND probe of the same model was served from cache in ~0-1ms and reported ok from the cached body; "Test all" then looked superhuman because every repeat was a hit. Two probes now reach the upstream twice, and the measured latency is real.
- P-2: A probe that was refused before any upstream call is now reported as a note ("not tested: ..."), not painted red. A probe pinned to a disabled account, or a provider with no active connections, produced an instant error with latencyMs ~0 that read as "model dead". The pin is not redirected on purpose, so the honest answer is that nothing was asked of the model.

## Verification
- Red-first: TestProbe_SkipsExactPromptCache failed before the cache-gate change (first probe reached upstream 0 times, second would have been a HIT); TestNonProbe_StillUsesExactPromptCache pins the feature is not regressed.
- Red-first: TestProbeModelForHealth_DisabledPinIsNotAttempted failed before the note classification (a not-attempted refusal had an empty note and a non-empty error); passed after.
- Full local gates: go vet ./..., go test ./... -count=1, bun test src (926 pass), bun run build, bun run lint (0/0).

## Fixed
- S1 (security, MEDIUM-HIGH): tightened the OAuth redirect_uri validation. validRedirectURI previously accepted any absolute http(s) URL, so an attacker-crafted ?redirect_uri= could point the authorization code at a foreign domain. It now only honors the host the dashboard is served on or a loopback address; foreign hosts fall back to the gateway's own callback, and javascript:/data: schemes are refused outright.
- S1: getAntigravityRedirectURI keeps its fixed loopback fallback. Deriving it from the request host would reintroduce the redirect via a spoofable Host header (the CI test TestGetAntigravityRedirectURI caught exactly this), so the fallback is a loopback constant and only an allowlisted ?redirect_uri= overrides it.
- S1 (documented hazard): all 25 OAuth routes sit OUTSIDE the RequireDashboardSessionAuth group (router.go:537, after the authed group closes at :528). Closing the redirect_uri gap is the primary fix; the auth-boundary decision on those routes is recorded for the owner.

## Verification
- Red-first: TestAntigravityAuthorize_RejectsForeignRedirectURI failed before the fix (attacker.example honored), passes after. TestAntigravityAuthorize_RejectsDangerousSchemes (javascript:/data:), TestAntigravityAuthorize_AcceptsOwnLoopback (legitimate loopback still accepted), TestAntigravityExchange_RejectsForeignRedirectURI all pass.
- Existing TestHandleAntigravityAuthorize (localhost:20130 loopback) unchanged and green.
- Local gates: go build ./..., go vet ./..., go test ./internal/handlers/oauth/ + ./internal/handlers/chat/, bun test src (928 pass), bun run lint (0/0).

## Fixed
- nous-resilience

## Verification
- Local full Go and web gates passed for this branch.

## Added
- `GET /v1/models?q=<term>` filters the model list to ids containing the term,
  case-insensitive (F11). The search runs after the per-key access filter, so it
  only ever narrows what the caller can already see; an absent or empty `?q=`
  returns the whole catalog, so existing clients are unaffected.

## Verification
- `TestHandleModelsQFilter` (substring narrows; no-match term returns empty — red
  first, `?q=` was ignored and returned all 3164), `..._CaseInsensitive`
  (`Claude` and `claude` agree), `..._AbsentListsEverything` (no `?q=` unchanged).
- `go vet`, `gofmt`, full `internal/handlers/chat` suite pass.

### Added
- **Keenable web search and web fetch provider (`keenable`).** `/v1/search` with `model: keenable/search` calls `POST https://api.keenable.ai/v1/search` (`max_results` capped at the API's limit of 50), and `/v1/web/fetch` with `model: keenable/fetch` calls `POST https://api.keenable.ai/v1/fetch` and returns the page as Markdown. Requests and answers are adapted in `internal/handlers/media/keenable_search.go`, the same way as the AI/ML API Toolbox lane.

  Both ids are listed by `/v1/models/web` from the registry entry. No key is needed: with no connection the lanes use Keenable's keyless paths (`/v1/search/public`, `/v1/fetch/public`, 1,000 requests per hour per IP). A connection with an API key moves the calls to the keyed paths, which only lift the rate limit. Every request names the app with `X-Keenable-Title: 9RouterX`; the key is attached only when the target is exactly `https://api.keenable.ai`, redirects are not followed, and the caller's own headers are not relayed upstream.

  Nothing changes for existing connections: no default, combo or fallback was touched.

### Verification

- `go test -count=1 -run Keenable ./internal/providers/ ./internal/handlers/media/`: registry entry, keyless and keyed paths, request/response mapping for search and fetch, per-page fetch errors, exact-host check, no redirect follow, no caller-header relay, keyless 429 status, `HandleSearch` and `HandleWebFetch` dispatch with no connection, bare `keenable` with a stored key.
- `cd web && bun test src/lib/providers.test.ts`: catalog wiring.

### Changed
- **One Keenable implementation.** This replaces the `keenable` entry from the providers batch (#39): the URL builders in `internal/providers/keenable.go` are removed, `KnownProviders["keenable"]` points at the keyed `POST` paths (the handler switches to `/public` when there is no key) and keeps `X-Keenable-Title: 9RouterX` in `StaticHeaders`, which the handler sends on every request. Fetch uses `POST /v1/fetch/public` with `{"urls": [...]}`: `GET /v1/fetch` and `GET /v1/fetch/public` are deprecated and stop working on 1 March 2027 (docs.keenable.ai/api-reference). The registry entry lists the lanes as `webSearch` and `webFetch`, so they show up under Web providers.

## Fixed
- freepi-oauth

## Verification
- Local full Go and web gates passed for this branch.

## Fixed
- F-1: FreePI device login no longer aborts at "token poll returned no access_token" while the operator is still completing GitHub login. Upstream signals PENDING with HTTP 200 and body `{"status":"pending"}`, which fell through to the token decoder, produced an empty AccessToken, and returned a message the retry loop in `internal/handlers/oauth/device.go` does not match on — so it surfaced as a hard error. The poll now decodes the status envelope (matched case-insensitively, covering `pending`, `authorization_pending` and `slow_down`) before the token shape and returns the `authorization_pending` sentinel the handler retries on. The former 202/404/429 handling is unchanged, and a 200 carrying a real access_token is never treated as pending.
- F-2: fixture tests pin all four poll outcomes — 200 `{"status":"pending"}` retries, 200 with a real access_token authorises, 403 `consent_required` surfaces as a real error, and 400 `{"code":"bad_request"}` surfaces as a real error (confirmed against the live upstream probe).

## Verification
- `TestFreepiPollPendingIsRetried`, `TestFreepiPollCaseInsensitivePending`, `TestFreepiPollConsentRequiredIsHardError` and `TestFreepiPollBadRequestIsHardError` were written first and failed against the unmodified tree with exactly the reported symptom, then passed after the fix. Existing `TestFreepiDeviceFlowConsentBeforePoll` and `TestFreepiDeviceFlowConsentFailedStops` remain green.
- Mutation proof: dropping `"pending"` from the envelope switch made the two pending tests fail with "want the authorization_pending sentinel"; restoring it returned green.
- Local gates: `go build ./...`, `go vet ./...`, full `go test ./... -count=1`, `bun test src`, `bun run build` all PASS.

## Fixed
- FP-1: device consent is recorded ONCE in Start() immediately after the device-code request (2 attempts, ~300ms delay, 6s timeout, 4xx stops). Removed the per-poll consent POST that could 4xx into a non-pending error and surface a silent "error" state. Revised the two tests that pinned the old order.
- FP-2: the token poll body is now {session_id, timezone, locale} (machine timezone/locale), not the consent shape.
- FP-3: success decode accepts `token || access_token` so a live body carrying `token` is authorized instead of failing "no access_token".
- FP-4: the pending envelope carries `retry_after` via a typed FreepiPendingError so the handler's poll loop can honour the upstream backoff.
- FP-5: added `internal/proxy/executor/freepi_handshake.go` (launchSessionHandshake): GET /ads/next?slot=banner with the full client header set, fire the imp_url, report the impression, all bounded and fail-open, state keyed by hashed token with TTL housekeeping.
- FP-6: non-pending/non-success poll bodies are logged for live diagnosis.

## Verification
- Red-first: TestFreepiDeviceFlowConsentFailedStops failed before the fix (Start returned a device code despite a 403 consent), then passed.
- Revised: TestFreepiDeviceFlowConsentInStart (was ConsentBeforePoll) now pins Start=device->consent and Poll=token only.
- Handshake unit tests: banner+imp+impression counts, header set, grace-window suppression, fail-open, TTL eviction.
- Local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run build, bun run lint all PASS.

## Fixed
- X-1: the freepi "suggested models" lane works. The registry ships a ModelsFetcher of Type "freepi" pointing at /client-version, but HandleSuggestedModels had no case for it, so the dashboard silently got an empty list. Added a `freepi` filter that reads the {models:[{id,free}]} shape and keeps only free==true rows, failing soft to an empty list on a payload with no models array.
- X-2: a freepi connection no longer stores a refresh_token it cannot use. FreePI device tokens last ~15 minutes and no refresher is registered, so a stored refresh_token made the background loop select the connection every tick and fail "no OAuth refresher for: freepi". The connection is now access-only and carries a re-login hint, so the honest state is visible instead of a per-tick error.
- X-3 is covered by X-1: the free lane now reads the live client-version roster, so a model the service stopped serving (deepseek-v4-flash) simply stops appearing.

## Verification
- Red-first: TestSuggestedModelsFreepiFree and TestSuggestedModelsFreepiNoModelsFailsSoft failed before the filter arm ("Unknown filter type"); pass after.
- X-2: TestFreepiDeviceFlowHandler now asserts the persisted connection has no refreshToken and carries accessTokenOnly + reloginRequired.
- Local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run build, bun run lint all PASS.

# Free-fallback chain tests no longer touch the live groq API

## Fixed
`TestFreeFallbackChain_*` seeded the provider under test with a local `httptest`
URL, but left the shared chat fixture's `conn-2` (provider `groq`) in place.
`conn-2` carries only an API key and **no** `baseUrl`, so
`getBestConnectionWithContext` could return it ahead of the seeded connection —
and with no `baseUrl` override it resolves to groq's catalog default, the real
`https://api.groq.com`. The first failed attempt was therefore a live outbound
call: green only when groq answered fast, red on an `http2: timeout awaiting
response headers` (it redded CI's race job after the v1.5.74 merge).

Each affected test now drops the catalog-seeded rows (`conn-1`, `conn-2`) before
seeding its own connections, via a small `dropCatalogSeededConns` helper — the
same `DELETE` the other chat tests already do. Every provider attempt in the
chain now runs against the test's own server.

## Verification
- Before: the first groq attempt logged `forward to https://api.groq.com/...`.
  After: every attempt logs `forward to http://127.0.0.1:...`.
- `go vet`, `gofmt`, and all `TestFreeFallbackChain*` tests pass; the full
  `internal/handlers/chat` suite passes (103s).

## Fixed
- free-catalog

## Verification
- Local full Go and web gates passed for this branch.

## Fixed
- `internal/handlers/chat/fallback.go`: the request trace used a bare type
  assertion `fwdErr.(*upstreamError)`, which misses a wrapped error and records
  the generic "error" instead of the provider's HTTP status. Extracted into
  `chatTraceStatus` using `errors.As`, so a wrapped `*upstreamError` now
  surfaces the real status on `/debug/traces`.
- `internal/mcpserver/mcpserver.go`: the stdio stop check used `err !=
  context.Canceled`, which misses a wrapped `context.Canceled` and logs a
  spurious warning. Extracted into `isStdioCleanStop` using `errors.Is`, and
  treats nil (clean EOF) as a clean stop.

## Verification
- `TestChatTraceStatus_WrappedUpstreamError` / `_DirectUpstreamError` /
  `_ZeroStatusFallsThrough` prove wrapped and unwrapped upstream errors surface
  the provider status, and a zero-status error falls back to the generic token.
- `TestIsStdioCleanStop_WrappedCanceled` proves a wrapped `context.Canceled` is
  treated as a clean stop; `_` variant covers nil / direct / real failure.
- `go build ./...`, `go vet`, full `internal/handlers/chat` (114s) and
  `internal/mcpserver` suites pass.

## Fixed
- BP-5: documented the three undocumented operator env knobs plus four secondary ones in README ("Optional runtime environment") and wiki/operations.md ("Optional runtime environment"): SEMANTIC_CACHE_MAX_BYTES (64MiB), SEMANTIC_CACHE_MAX_ENTRY_BYTES (512KiB), STREAM_STALL_TIMEOUT_MS (360000 = 6m, with the 9ROUTERX_/NINEROUTER_ legacy spellings and the 120s free-tier budget), SEAT_ATTEMPT_BUDGET_MS (0 = policy default), plus ROUTE_HEADERS, URL, SERVICE_BACKEND.
- BP-6: five conditional-only components in App.svelte (AddProviderFromLinkModal, ImportProviderModal, OAuthCallbackView, WebhookTargetsView, PlansView) and the two analytics sub-views (CacheAnalyticsView, CompressionAnalyticsView) are now dynamically imported, so they no longer inflate the first-load bundle.

## Verification
- No Go tests (docs only for BP-5); gate = the env table is present in both files.
- bun run lint 0/0; bun test src 928 pass; bun run build PASS; svelte-check back at the 63-error baseline (was 67 after the first conversion pass because the analytics await blocks were missing their markup).

## Fixed
- devin-withdrawn

## Verification
- Local full Go and web gates passed for this branch.

## Removed
Dead functions/types with zero callers, zero string-literal references, and no
reflection/interface reach (verified per symbol before deleting):
- `validateJSONSchema` (internal/guardrails/json_schema.go) — duplicate of the
  live `schemaValidate`.
- `bypassResponse` (internal/handlers/chat/bypass.go) — its shape was never
  used; `handleBypassRequest` builds its own anonymous structs.
- `visionProviders`, `pdfProviders`, `modelHasCapability`
  (internal/handlers/chat/combo.go) — a hand-maintained provider list that
  drifted from the real capability source (`capabilityFlag`).
- `modelLockoutSkipped` (internal/handlers/chat/strategy_omniroute.go) — the
  callers sweep the db lock directly; only `modelLockoutRecord{Failure,Success}`
  stayed in use.
- `removeEnvVar` (internal/handlers/media/hermes_yaml.go).

## Verification
- `go build ./...`, `go vet` on the touched packages, and full
  `internal/handlers/chat` (115s), `internal/guardrails`,
  `internal/handlers/media` suites pass.
- Deletion is behavior-neutral: all seven were unexported and unreferenced, so
  no exported surface changed.

## Changed
- A-5: `TestOVHModelPacingAndOptionalAuth` slept through two real 30s
  `ovhModelInterval` waits (60s wall clock) to assert same-model pacing. The
  pacer now reads an injectable clock (`ovhNow`) and sleep (`ovhWait`), and the
  test drives a fake clock that asserts the same-model call waits exactly one
  interval while a different model stays immediate. The `internal/proxy/executor`
  package dropped from 82s to 19s; the assertion is now exact (previously it
  only checked elapsed >= interval).

## Verified (no code change)
- A-4 arena: `arena-ai` is registered and wired (`executor/init.go:299`, with
  `lmarena`/`arena` resolving to it) and exported surface is intact. One gap to
  flag, not silently gloss over: the executor itself has no unit test — the only
  arena tests cover the dashboard playground (`arena_test.go`). Closing as wired;
  executor-level coverage remains available follow-up.
- A-2 trae: the executor authenticates with a static JWT (`Cloud-IDE-JWT`, see
  `traeHeaders`); there is no refresh-token path in the tree at all, so the
  "drop the stored refresh_token" premise is inapplicable on this version.
  Nothing to remove.

## Verification
- Mutation-checked: reverting the pacing formula makes the new test fail.
- `go vet` clean; full `internal/proxy/executor` suite passes in ~19s.

## Docs
- "Research References" subsection under Acknowledgments: the 10 gateways/tools
  the v1.7.0 work was scoped against, each with its license verified from the
  repository's own LICENSE file (not assumed). Three corrections vs. the task's
  working table: new-api is AGPL-3.0 (not Apache-2.0), gpt-load is MIT (not
  GPL-3.0), caveman is Apache-2.0. No source from these projects is copied into
  9RouterX — patterns only.
- Knobs table: documented the v1.7.0 environment knobs that were previously
  undocumented (request redaction, response compression, refresh deferral,
  responses recovery, cache-align, streaming semantic cache, guardrail chain,
  tool-catalog shrink), each with its default-OFF behaviour stated explicitly.

## Added
- Reversible compaction (B10, HEADLINE). When the dashboard `reversibleCompaction`
  setting is on, the context squeezer's Pass-1 shortening becomes REVERSIBLE: an
  oversized tool output or file is parked in a process-wide TTL store under a
  compact `[9rx-ref:id]` marker (instead of permanently dropping its middle), and
  a new `get_original_context(id)` tool call returns the original bytes verbatim.
- Marker shape: `[9rx-ref:<id>]` plus a pointer to `get_original_context`. The id
  is content-derived (SHA-256), so identical content maps to the same id and a
  marker re-resolves across requests carrying the same context.
- TTL store (default 6h) with lazy eviction; a lapsed or unknown id answers with
  a clear miss so the recall tool can say "expired / not found" rather than
  serving stale or empty content.
- Default OFF via `reversibleCompaction`: unset = the historical permanent
  squeezer path, byte-identical (Pass-1 still elides the middle, no marker, no
  store write).
## Verification
- Red-first: `TestStoreAndRecall_*` / `TestSqueeze_Reversible_*` failed to build
  before the store and the reversible branch existed.
- Store: round-trip intact; unknown id = clear miss; TTL expiry = clear miss;
  marker is compact and carries the prefix; deterministic ids for same content.
- Squeezer: reversible mode parks + emits a `get_original_context` marker and the
  original is recoverable verbatim; permanent mode still loses content (OFF
  byte-identical, no marker); a fitting conversation is a no-op in either mode.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Weighted credential scheduling (B8). With the dashboard
  `weightedCredentialScheduling` setting on, connections are drawn proportionally
  to an operator-assigned per-connection weight (`data.scheduleWeight`): weight
  3:1 across two candidates yields a 3:1 draw distribution over many requests.
- Weight 0 excludes a connection from rotation (the operator parked it out);
  absent weight = egalitarian (weight 1), so an unweighted pool behaves exactly
  as today. If every candidate is weight 0 the original order stands — never drop
  the whole credential pool.
- Default OFF: unset = the historical egalitarian priority order, byte-identical.
## Verification
- Red-first: `TestWeightedSchedule_*` failed to build before `weightedSchedule`
  existed.
- Gate off = order preserved byte-identical; weight 0 excluded; absent weight =
  egalitarian; 3:1 draws ~3:1 (deterministic rand, no wall clock); all-zero falls
  back to the original order.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Context-window fallback (B7). When enabled, a combo reroutes to the first
  candidate whose context window fits the estimated request size (cheap chars/4
  estimate via the existing prompt-token estimator). A request that would
  overflow the leading candidate skips to the smallest window that fits — the
  cheapest sufficient model wins — and a request that already fits stays at the
  first (cheap) candidate.
- Default OFF via the dashboard `contextWindowFallbackEnabled` setting: unset =
  never reroute, the historical byte-identical combo order. A candidate whose
  catalog declares no window is skipped (cannot be judged); if nothing fits, the
  loop falls through to the normal exhaustion path rather than forcing an unfit
  candidate.
- Distinct from F3 learned caps, which clamp max_tokens rather than rerouting.
## Verification
- Red-first: `TestContextWindowFallback_*` failed to build before
  `contextWindowFallback` existed.
- Gate off = never reroute; overflow skips to fit; fits stays at first; no
  declared window cannot judge; none-fit is no reroute.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Complexity routing strategy (B6), the 14th combo strategy. When an operator
  selects "complexity" for a combo, the ladder is ordered by prompt complexity:
  a light turn (short text, no image, no tools) floats the CHEAP entry to the
  front, saving cost; a heavy turn (an image, tools, or a long technical prompt)
  floats a CAPABLE entry first, because a cheap text-only model would fail it.
- Cost comes from the pricing table (`strategyCostPer1M`); the capability signal
  is free-tier membership (`pricing.IsFreeModel`) — free models are the cheap
  text-only entries that cannot serve a heavy turn. Ties keep the operator's
  stored order (stable sort), so the strategy never silently reorders when it
  has no signal.
- Default OFF in effect: the strategy only acts when selected for a combo, so an
  operator who never picks it sees zero change. Parity across both dispatch
  lanes: `routeComboModels` serves both the chat-completions and messages paths.
## Verification
- Red-first: `TestComplexityOrder_*` failed to build before `ComplexityOrder`
  existed.
- Light prompt prefers cheap; heavy prompt (long + code + tools) prefers
  capable; image counts as heavy even when short; single candidate is a no-op;
  tie keeps stored order.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Statusline status endpoint (B5): `GET /api/statusline` serves a compact JSON of
  today's usage — totals plus per-provider and per-model rows, each carrying
  requests / errors / promptTokens / completionTokens / cost — for statusline
  integrations such as Claude Code or OpenCode. It reads only today's
  usageHistory (local-midnight cutoff) and never touches a live provider, so it
  is cheap enough to poll every few seconds.
- Default OFF via the dashboard `statuslineEnabled` setting: an operator who
  never turned it on gets a 404, so the route is effectively absent. When on it
  sits inside the `RequireDashboardSessionAuth` group, so it is never publicly
  reachable — a same-host statusline authenticates with the local CLI token or
  session the dashboard already uses.
## Verification
- Red-first: `TestStatuslineEnabledServesJSONShape` returned 404 (route absent)
  before the handler existed; green after.
- `TestStatuslineDisabledByDefault` (setting off = 404, default OFF);
  `TestStatuslineEnabledServesJSONShape` (ON = JSON shape with
  totals/byProvider/byModel/generatedAt and the seeded request in totals);
  `TestStatuslineSettingRoundTrips` (fresh install false, opt-in true).
- Auth refusal is not re-tested here — the route mounts in the
  `RequireDashboardSessionAuth` group the middleware package already pins.
- Route registered in both tables (RegisterRoutes + SetupDashboardRoutes) so it
  cannot 404 in one place while green in the other.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Agent/contributor quick-rules index at `docs/agents/`: `core-engineering.md`
  (default-OFF byte-identical, TDD red-first, per-PR gates, changelog
  discipline), `ship-protocol.md` (one PR per item, no bump between PRs,
  forbidden operations, commit convention), and `platform-hazards.md`
  (CRLF/gofmt hazard, web/dist embed race, Git-on-this-checkout traps, the
  fastjson seam). These are the rules that previously lived only in task files
  and AGENTS.md's prose, extracted so an agent reads them before the first edit.
- AGENTS.md now links the index up top so it is discoverable.
- Placed under `docs/agents/` (tracked) rather than `.agents/` because
  `.gitignore` deliberately excludes `/.agents/` as per-machine tooling, not
  project content. AGENTS.md stays the full reference.
## Verification
- All three files present and linked from AGENTS.md; relative links resolve.
- No emoji, no unusual non-ASCII, valid markdown tables/anchors.
- Docs-only: no runtime code touched, so `go build`/`go vet`/`go test` are
  unaffected (B4 is n/a docs by spec).

## Added
- Tool-catalog compression (B3). When enabled, the `tools` array on a chat
  request is shrunk before dispatch: long descriptions, examples and schema
  prose are stripped so a large catalog stops costing a big token prefix on
  every turn. Every tool stays present and callable, and every constraint the
  model needs to emit a VALID tool call is preserved — name, type, enum,
  default, required, const, `$ref`.
- Default OFF via `9ROUTERX_TOOL_CATALOG_SHRINK=1`; unset keeps the request body
  byte-identical to what arrived. Wired in the chat request path right after the
  A12 cache-align hook, so the shrink applies before routing/caching/dispatch.
## Verification
- Red-first: `TestShrinkToolCatalog_*` failed to build before `ShrinkToolCatalog`
  existed.
- Gate off = byte-identical (marshal before/after equal); ON strips prose and
  reduces size while keeping all 55 tools; constraints (enum, default, required,
  const, `$ref`, type) survive; a body with no/empty tools is a no-op either way.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Quota-wait / backpressure mode (B2). When every connection in a combo is
  quota-exhausted, the request can now be held until the earliest known reset
  (bounded, default 60s) and retried, instead of returning a hard 429 immediately.
- Dashboard `quotaWaitEnabled` setting turns it on; `quotaWaitMaxSeconds` caps the
  hold (zero/negative falls back to the 60s default). Default OFF = fail-fast, the
  historical byte-identical combo-exhaustion path.
- The hold only fires on a real quota exhaustion (429) with a reset the upstream
  actually reported; a reset beyond the budget holds only up to the budget then
  429s; no reported reset fails fast rather than blocking on a guess. Wired into
  both the chat-completions and messages combo passes.
## Verification
- Red-first: `TestQuotaWaitDecision_*` failed to build before `quotaWaitDecision`
  existed.
- Decision contract (pure seam, clock-injectable): gate off = fail-fast;
  reset-in-window holds until reset; reset-beyond-budget caps at the budget then
  429; no known reset fails fast; unset max-wait falls back to 60s.
- Full `./internal/handlers/chat` suite green unchanged (existing combo-exhaustion
  + retry-after tests pin the byte-identical OFF path).
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Docs
- i18n documentation (B1): added `docs/i18n/{id,zh-CN,ja}/` with a translated
  README plus core setup docs (quickstart, providers, combos, free-tier catalog,
  optional env knobs). English remains the main site and the source of truth;
  these are additional translations with English fallback.
- README language badge linking English / Bahasa Indonesia / 中文 / 日本語.
- Verification: valid folder structure, markdown tables intact, relative links
  resolve, no emoji, no unusual non-ASCII beyond the em-dashes the README
  already uses.
- Note: the `id` translation is a draft pending owner (native-speaker) review
  before final merge sign-off; `zh-CN`/`ja` are machine-translated.

# Audit and analytics reads now fail loudly on truncation

## Fixed
- `VerifyAuditChain` (internal/db/auditlog_chain.go) checks `rows.Err()` after the
  scan loop. A read that fails partway (cancelled context, dropped connection,
  locked page) previously ended the loop early and returned an "intact" verdict
  over only the rows seen — a truncated audit log reported as clean, defeating
  the tamper-evident chain.
- The two `BackfillCompressionAnalytics` scan loops (requestDetails and
  usageHistory passes) check `rows.Err()`. A partial read would silently skip
  compressed rows and undercount savings. Logged, not fatal: this is a
  best-effort startup migration and must not abort schema init.
- `HandleGetBurnRate` budget projection checks `rows.Err()` and returns a 500
  instead of under-reporting armed budgets from a partial read.
- `PersistentLRUStore.Hydrate` checks `rows.Err()`. A truncated hydrate used to
  report success while the cache was missing entries that exist on disk,
  causing silent misses.

## Verification
- Source-guard tests (`*_ChecksRowsErr`) deterministically assert each loop
  checks `rows.Err()`, failing if a future refactor drops the check.
- `go build ./...`, `go vet`, and the full `internal/db`,
  `internal/handlers/dashboard`, `internal/semanticcache` suites pass.

## Added
- Guardrail chaining (A14). With the knob on, EVERY guardrail policy that
  matches a request across the scope chain (global -> provider -> model ->
  apikey) runs in order against the content, their findings are merged, and the
  strictest action wins (a `mask` from one and a `block` from another resolve to
  `block`). A masking guard threads its rewritten text into the next guard, so a
  later detector sees redacted content rather than the original secret.
- `Chain` exposes the same `Scan`/`ScanJSON`/`Enabled` surface as a single
  Engine, so the inbound tap holds either without knowing which.
- Default OFF via `9ROUTERX_GUARDRAIL_CHAIN=1`; unset keeps the historical
  single-guardrail behaviour (most-specific policy wins outright) — identical
  resolution, byte-identical enforcement.
## Verification
- Red-first: `TestResolveChain_*` / `TestChain*` failed to build before `Chain`
  existed.
- Gate off returns exactly one engine (last-wins, matching `Resolve`); gate on
  runs all matching policies (strictest wins); mask carries into the next guard
  (both PII and injection findings present); empty/malformed chain is inert or
  skips the bad row.
- Existing guardrail suite (engine, middleware, inbound taps) green unchanged.
- go vet clean; full `go test ./... -count=1` green.

## Added
- Streaming semantic cache hit (A13). A STREAM request can now be answered from
  an entry a prior identical stream stored: the hit is replayed one SSE event at
  a time (flushed per event, never one giant chunk that some client SDK parsers
  time out on) with `Content-Type: text/event-stream`, and it dispatches nothing
  upstream and does not double-count usage — the existing RecordHit/tokensSaved
  path accounts for it. Store format is the stream aggregator's own payload
  (pure SSE bytes including the terminal `data: [DONE]`), saved with no new DB
  column.
- The streaming lane uses the SAME BuildCacheKey (session+model+prompt) as the
  non-streaming cache, namespaced under a `stream:` prefix so a stream answer
  never serves a non-stream request (different Content-Type).
- Default OFF via `9ROUTERX_STREAMING_SEMANTIC_CACHE=1`; unset keeps the
  streaming lane rejecting cache lookups/stores outright (the historical
  behaviour, still pinned by `TestSemanticCache_StreamBypass`).
## Verification
- Red-first: `TestStreamingCache_*` failed to build before `SetStreamingEnabled`
  existed; `TestSemanticCache_StreamBypass` proves the OFF path is unchanged.
- Round-trip (store SSE -> lookup returns it, content type event-stream); lane
  separation (a non-stream twin does NOT hit a stream entry); empty body never
  stored; gate off rejects both store and lookup.
- `replaySSE` flushes once per event and a cancelled client context stops the
  replay early (no writes, no flushes).
- go vet clean; full `go test ./... -count=1` green.

## Added
- Cache-aligned tool ordering (A12). When the client's `tools` array is
  insertion-order-dependent, two logically identical requests can carry
  different byte prefixes and miss a provider's prompt cache. With the knob on,
  ONLY that array is stable-sorted by function name (tie-break: the tool's own
  raw bytes, so duplicate names still land deterministically). Messages, content
  blocks, system and `tool_choice` are conversation semantics and stay
  byte-untouched, as is each tool object's own formatting.
- Default OFF via `9ROUTERX_CACHE_ALIGN=1`; unset keeps the request body
  byte-identical to what arrived.
## Verification
- Red-first: the suite failed to build before `CacheAlignTools` existed.
- Sort fires for OpenAI (`function.name`) and Claude (top-level `name`) shapes;
  multiset of tools unchanged; two out-of-order-but-identical requests align
  byte-identical; duplicate-name tie-break deterministic; no-tools / empty /
  single / already-sorted are byte-identical no-ops; malformed body is a no-op;
  `tool_choice` and non-tools fields undisturbed; env gate defaults off.
- `go vet ./...` clean; full `go test ./... -count=1` green.

## Added
- Optimistic-lock version token (A11) on `PUT /api/combos/{id}`. The editor sends
  the combo's `updatedAt`; when it differs from the row's current `updatedAt`
  (someone else saved in between), the edit is blocked with 409 instead of
  silently overwriting a concurrent edit.
- Absent `updatedAt` = off (save directly), the historical default.

## Verification
- Red-first: `TestCheckOptimisticVersion` (absent=off, matching passes, stale
  conflicts, empty-current still compares) failed to build before
  `comboVersionConflicts` existed, green after.
- go build + go vet + gofmt clean; dashboard suite green.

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

## Added
- Capability auto-grouping for the combo model picker (A8). With the toggle on,
  the picker re-partitions the flat provider list into Vision / Reasoning /
  General groups so an operator picks a model by what it can do rather than by
  which provider it came from. A model lands in its strongest bucket (vision
  beats reasoning), so every model still appears exactly once — nothing is lost
  or duplicated by the regrouping.
- Default OFF via the dashboard `comboCapabilityGrouping` setting; unset keeps
  the picker grouping by provider exactly as before.
## Verification
- Red-first: `pickerData.capability.test.ts` failed to import
  `autoGroupByCapability` before it existed.
- Gate off returns the provider groups unchanged; gate on partitions into
  vision/reasoning/general with the strongest-bucket rule (a vision model does
  not also appear in general); an empty provider list yields no groups.
- Settings parse + repo round-trip for the toggle (missing key = false,
  wrong type = false).
- `tsc -b` clean; svelte-check ratchet at baseline (63 errors, 0 new unresolved
  identifiers — the two `ResolvedPickerExtras` duplicate errors are pre-existing
  on main); `bun run build` + embedded `go test ./...` green.

## Added
- Auth refresh deferral (A7, default OFF via `9ROUTERX_REFRESH_DEFERRAL=1`).
  `RunRefreshDeferred` adds TryLock semantics to the per-connection refresh slot:
  gate OFF keeps the current blocking path byte-identical; gate ON tries the lock
  once, and a caller that loses the race (a refresh already in-flight) returns
  immediately with the token it ARRIVED with instead of waiting for the in-flight
  exchange. The winner completes the exchange and persists it, so the next
  request adopts the fresh token via the existing adoption path.

## Preserved
- iFlow/Kiro passthrough is untouched: a caller whose own credential is not the
  stored accessToken still keeps its own secret (that logic lives in
  refreshOAuthLocked, not the oauth slot).
- A caller that wins the lock runs the full exchange exactly as the blocking
  path does.
- IsExpired has a 60s grace, so a non-waiting caller carries a valid token, not
  a dead one; today a failed refresh is already non-fatal (caller continues with
  its arrival token + log.Warn).

## Verification
- 4-way `TestRunRefreshDeferred`: gate OFF blocking; gate ON TryLock won; gate
  ON with a refresh in-flight returns fast with the caller's arrival credential
  and runs zero exchanges. (The iFlow/Kiro passthrough is asserted at the
  gemini_handler level, where the stored-vs-arrival comparison lives.)
- go build + go vet + gofmt clean.

## Added
- A circuit breaker opening now triggers an operator notification
  (`resilience.circuit-open` → webhooks/telegram fan-out), delivered only when a
  Telegram/webhook target is configured — opt-in off by default.
- The breaker state itself is unchanged: the open hook is a package var wired at
  boot (`resilience.SetOnOpen`), nil by default so the breaker's behavior is
  identical until a target exists. No new breaker logic.

Note: the read-only breaker panel was already exposed at `GET /api/resilience`
(dashboard) and the A2A skill; A6 only adds the OPEN notification.

## Verification
- `TestOnOpenHookFiresOnOpen` (hook fires exactly once on OPEN with the provider
  name) + `TestOnOpenNilHookSafe` (unwired hook never panics) green.
- go build, go vet, gofmt clean; internal/resilience + internal/app suites green.

## Added
- Operator-configurable request redaction applied to the stored `requestDetail`
  payload before it is persisted. Set
  `9ROUTERX_REQUEST_REDACTION=bearer|api-key|email` to mask bearer tokens, api
  key values, or email addresses. Empty/unset keeps the payload complete (the
  historical default), so an unconfigured gateway is byte-identical to before.

## Verification
- Red-first: `TestRedactRequestDetail_*` (off keeps payload byte-identical;
  bearer/api-key/email each mask their value while leaving unrelated fields
  intact) + `TestRedactionPresetFromEnv` (empty→off, each preset, bogus→off)
  all failed to build before `RedactRequestDetail` existed, green after.
- go build, go vet, gofmt clean; internal/handlers/chat usage tests green.

## Added
- Codex `/v1/responses` continuation recovery, default OFF via
  `9ROUTERX_RESPONSES_RECOVERY=1`. When enabled and the upstream rejects the
  prior-turn reasoning signature / encrypted_content, the corrupted reasoning
  item is dropped from the history and the request is retried exactly once.
- Scope: Codex /responses lane only. The opencode-zen lane keeps its existing
  unconditional request-side drop and is untouched.

## Verification
- Red-first: `TestForwardCodexRecoveryPolicy` 3-way contract — signature error +
  enabled retries once (upstream called exactly 2x), a non-signature error keeps
  the single-attempt path (no over-match), flag off is byte-identical single
  attempt; a failed retry surfaces its own error (never swallowed).
- `TestClassifySignatureError` / `TestStripCorruptedReasoning` unit tests.
- `TestResponsesRecoveryEnvName` pins the exact knob spelling: the canonical
  `9ROUTERX_` name enables and the typo'd `ROUTERX_` spelling must NOT. Added in
  the pre-bump cross-check audit, which caught the missing `9` prefix that had
  orphaned the feature from the documented config surface.
- go build + go vet + gofmt clean; full ./internal/proxy/executor suite green.

## Fixed
The daily-cost and request-limit soft-budget warnings used a hard-coded 90%
spend ratio, ignoring the per-key/per-plan `AlertPct` that the token-quota
warning already honoured. A key/operator setting an `AlertPct` of e.g. 50 got a
soft warning only at 90% spend for cost/requests while the token axis warned at
50%.

Both the daily-cost and request-limit warnings now read `AlertPct`
(`dailyCostWarnAt`), falling back to the historical 90% when unset — so an
unconfigured key behaves exactly as before.

## Verification
- Red-first: `TestDailyCostWarningHonoursAlertPct` (AlertPct=50 warns at 60%
  spend) failed before the change, green after.
- Existing `TestScannerConditionTriggers` (default 90%) and
  `quota_pressure_triggers_notification` still green (fallback preserved).
- go vet, gofmt clean; internal/notifications suite green.

## Added
- Global, operator-configurable JSON request-body ceiling via
  `9ROUTERX_MAX_REQUEST_BODY_BYTES` (bytes). Raises the chat/embeddings limit;
  the media lanes keep their own larger 128MB ceiling regardless.
- Default (unset, empty, or non-numeric) keeps the 10MB default — an
  unconfigured gateway is byte-identical to before.

## Verification
- `TestResolveMaxBodyBytes` (unset/negative/positive), `TestMaxRequestBodyBytesFromEnv`
  (env unset/garbage/32MB), and the existing `TestMaxBodyByPathCeilings` /
  `TestBodyLimitRulesCoverMediaUploads` media ceilings all green.
- go vet + gofmt clean; `./internal/{middleware,app,db}` suites green.
- Docs: README + wiki/operations.md gained a `9ROUTERX_MAX_REQUEST_BODY_BYTES` row.

## Fixed
- A-1 (headroom byte-gain guard): the guard compared only the WHOLE body, so a tool-heavy request (90 KB of unchanged tool schemas plus a message list that halved) was discarded whenever the body shrank under 5%. It now commits when either the messages or the body shrank meaningfully (5% and at least 256 bytes for the message delta, so a few bytes off a tiny message is not treated as a saving), and still refuses any body that grew on the JSON round-trip.
- A-12 (token-saver chain order comment): the comment claimed headroom "never sees the prompt this process is about to add", which is false — headroom receives the style prompts injected above it and RTK-compressed tool output. The comment now states the real order and the deliberate double-compress path; the global prefix/suffix prompt is the one headroom does not see.

## Not fixed (premise refuted on verification)
- A-11 (capacity-adapter partial-map merge): the audit claimed `applyCapacityAdapters` replaces the whole map on a partial write. In this tree `updateSettings` already merges at the raw JSON level before `parseSettings` runs, and `parseSettings` starts from `DefaultSettings()`, so a partial write never drops other pools. No change made; recorded as a refuted finding.

## Verification
- A-1 red-first: `TestCompress_CommitsToolHeavyMessageSaving` and `TestCompress_RefusesGrowingBodyEvenWhenMessagesShrink`; the existing phantom-savings table (including the 100→90 byte case that must stay rejected) still passes.
- Local gates: `go build ./...`, `go vet ./...`, `go test ./internal/headroom/ ./internal/handlers/chat/ ./internal/db/ -count=1` all PASS.

## [v1.5.69] - 2026-11-30

### Fixed
- G-1: removed the stale "155 providers / 248 free models" claims from `seo.go` page descriptions, the `template.go` meta description / og:description / twitter:description and the JSON-LD schema; replaced with source-derived 394 providers / 227 free models. `site/llms.txt` synced with the same counts and the MCP guide link.
- G-1: readme.html canonical and og:url now point at `readme.html` instead of the homepage root; wiki templates already used per-slug canonicals.
- G-2: Telegram footer/nav links in the site templates now carry an inline SVG icon (no new asset or dependency).

### Verification
- `TestSeoClaimsAndCanonical` was TDD-led: failed before the edits on stale claims, hardcoded readme canonical and a non-per-slug wiki template; green after. It generates the site with fixtures, parses every JSON-LD block, checks canonical/og:url per page and confirms the sitemap includes the MCP guide.
- Mutation proof: reverting the canonical to the homepage root made the guard fail in both source and generated-output checks; restoring returned green.
- `go test ./tools/sitegen/...` green.

### Added
- M-1: `wiki/mcp.md` documenting the built-in MCP server from `internal/mcpserver` source: stdio and HTTP POST `/api/mcp` transports, `ROUTERX_MCP_TOKEN` auth (empty token disables the server), bearer/`X-MCP-Token` headers, all 14 tools with descriptions from `toolDefinitions()`, client config and JSON-RPC `tools/list` / `tools/call` examples. Registered in `seo.go` page descriptions and `site/llms.txt`.
- M-2: compact MCP Server section in README Key Features linking to the guide.

### Verification
- `TestMcpGuide` was TDD-led: failed with missing `wiki/mcp.md`, then green after the guide and wiring. It parses the 14 tool names from the source dispatch table and requires each in the doc.
- Site generation run locally: `_site-check/mcp.html` produced with token contract and listed in `sitemap.xml`.
- `go test ./tools/sitegen/...` green.

### Added
- D-1: replaced the text-only CLI list with a centered logo table (13 locally shipped logos in `docs/cli-logos/`, no hotlinks), keeping the IPv6 note and setup examples below it. Heading stays emoji-free so the nav anchor `#supported-ai-coding-clients` still resolves.
- D-2: Contributors section before Star History using contrib.rocks in the decolua pattern, with an inline icon mapping in sitegen.

### Fixed
- D-3/D-4: synchronized hand-written free catalog counts from `internal/providers/freemodels.go` (source: 227 models across 35 providers, 24 keyless) in README, `wiki/index.md`, `wiki/providers.md` and `wiki/comparison.md`. Generated PROVIDERCOUNT markers left untouched (394 providers).

### Verification
- New sitegen guards `TestReadmeCliAndContributors` and `TestFreeCatalogClaimsMatchSource` were TDD-led and failed before the edits (0 images / stale 248 counts), then passed.
- All 12 nav anchors resolve to existing headings; `go test ./tools/sitegen/...` green; `bun test src scripts` 939 pass.
- Note: the CLI/Contributors/count work is one D1 commit rather than four commits; task IDs are named in the body.

### Added
- L-2: Telegram button (`https://t.me/aiclub_id`, brand #26A5E4 SVG) under the sign-in panel, visible in every panel state, with `Telegram — AICLUB` i18n in id/zh dictionaries.
- L-3: GitHub/Docs header pills use the uiverse `elijahgummer/bright-chicken-11` treatment (MIT attribution in a style comment), rebound to `--9x-*` tokens; shine-sweep and ring effects gated behind `@media (hover: hover)` and disabled under `prefers-reduced-motion`.
- L-4: `LoginView.test.ts` source guard for the Telegram link, uiverse classes, mobile caption, attribution, hover gate and i18n keys.

### Fixed
- L-1: the default-password hint rendered as `default password is123456`; added a literal space so the mask code chip is separated.

### Verification
- Visual audit before/after at 375px and 1280px, light and dark themes (`web/e2e/_audit-login/before-*.png`, `after-*.png`). DOM inspection: h1 width stable across scramble samples (no layout flash), pills within viewport at both widths, `overflowX = 0` in all four AFTER states, Telegram button visible at mobile 375px (box x=41 w=293 h=36).
- L-4 mutation proof: replacing the Telegram href made `ships the Telegram link` fail; restoring returned 6/6 green.
- `bun test src scripts` 945 pass; `bun run ratchet:svelte` 0 new errors (63 baseline); `bun run build` green; `go test ./tools/sitegen/...` green.
- Note: light theme is an operator class (`.light` on `<html>`), not OS `colorScheme`; audit toggled the class to capture light screenshots.


## [v1.5.68] - 2026-11-30

### Added
- X-1: registered `freepi` (OAuth device flow + API key) with aliases `fp`/`free-pi`, 29 upstream models, base URL `https://api.freepi.ai/v1/chat/completions`, and web catalog artwork.
- X-2: `ForwardFreepi` executor with a per-token capacity-one FIFO queue, `x-client-version` header (env `FREEPI_CLI_VERSION`, 426 auto-lift with one retry), `max_tokens` clamp to 256 (env `FREEPI_MIN_MAX_TOKENS`, cap 4096), and bounded queue wait.
- X-3: OAuth device-flow helper with consent recorded before token poll (version "4", 6s timeout, 899s device-code lifetime).
- X-4: 24h conversation-to-account affinity pin.
- X-5: `/client-version` fixture test (min, default_model, models) from a manual 2026-11-30 probe.
- X-6: FreePI added to both free-tier catalogs (ad-supported credits, no invented monthly cap).
- X-7: guard tests `freepi_present` and `freepi_queue_limit_1` in `dispatch_lane_test.go` with mutation proof (removing the registry entry made the guard fail; restoring returned green).

### Not implemented (reported, not claimed)
- The 403 `ads_required` auto-handshake and the 200 pin-mismatch synthetic-403 path from the upstream executor are not ported. They need a live FreePI account to verify and are owner-gated.
- The device-flow backend helper is not wired into the AddConnectionModal UI; no live account was available for an end-to-end validation.
- Per the live 2026-11-30 `/client-version` probe, three models are flagged free (the brief listed four); the test asserts live evidence.

### Verification
- Each new behavior was TDD-led: failing test observed before implementation, green after. Queue serialization, clamp, device-flow ordering, affinity and models fixture all pass.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run ratchet:svelte` green (0 new errors, 63 baseline).
- No credential value appears in code, tests or fixtures.

### Added
- AUD-1: admin-only `DELETE /api/audit` with optional `?before=<RFC3339>` for partial clear. Reuses `pruneAuditLogsBefore`; anonymous callers get 401/403.
- AUD-2: two-step Clear button in `AuditLogView.svelte` with confirmation, list refresh, and id/zh translations. Clearing starts a fresh hash chain.
- UI-1: hashed API keys no longer show disabled eye/copy buttons that read as broken controls; a permanent "stored hashed - rotate to copy" hint replaces them and Regenerate stays in the row menu.

### Verified already present (no code change)
- UI-2: `web/src/lib/clipboard.test.ts` already covers the textarea/execCommand fallback for non-secure contexts and the `navigator.clipboard.writeText` reject path; `handleCopy` reports success/failure via notifications.
- UI-3: `internal/handlers/dashboard/apikeys_reveal_test.go` already guards revealable=true for legacy plaintext rows and revealable=false for hash-only rows, with the NOT_REVEALABLE tooltip on the hashed row.

### Verification
- AUD-1 TDD: `TestHandleClearAuditLogs` failed with undefined `HandleClearAuditLogs`, then passed after adding Repo methods, handler and route. `TestDeleteAuditRequiresAdmin` confirms auth gating.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run ratchet:svelte` green (0 new errors, 63 baseline).

### Added
- O-5: bounded the semantic cache by bytes (64 MiB total, 512 KiB per entry) with env overrides (`9ROUTERX_SEMANTIC_CACHE_MAX_BYTES`, `9ROUTERX_SEMANTIC_CACHE_MAX_ENTRY_BYTES`) and byte-aware LRU eviction.
- O-6: added a singleflight helper that collapses concurrent identical prompt-cache misses into one upstream call (non-streaming only).

### Verified already present (no code change)
- O-7: per-provider circuit breaker with closed/degraded/open/half-open states, exponential backoff capped at 8x, 1-probe half-open, and controller integration before dispatch already exist in `internal/resilience/` with `controller_test.go`, `circuitbreaker_test.go` and `resilience_wiring_test.go`. SQLite persistence of breaker state is NOT implemented; recorded as a gap rather than claimed.
- O-8: `cache_control` is already handled in `internal/translator/openai_filter.go` (preserve quirk), `internal/proxy/executor/transform.go` (per-provider strip) and usage parsing in `internal/handlers/chat/usage.go` + `internal/translator/response.go`. The task's premise that `cache_control` is absent from `internal/` is stale (150 hits in v1.5.67 baseline).

### Verification
- O-5 TDD: byte-budget tests failed with undefined `NewLRUStoreWithBytes`, then passed after implementation.
- O-6 TDD: singleflight tests failed with undefined `promptMissFlight`, then passed after implementation; stabilized with a hold window and verified 10/10 consecutive runs.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` green.
- Existing breaker and cache_control test suites green; no existing test was weakened or removed.

### Added
- O-1: cached resolved DNS addresses in the safe transport (45s success TTL, 3s error TTL). The SSRF `ControlContext` guard still checks the resolved address on every dial; literals bypass the resolver.
- O-2: optional `9ROUTERX_GOMEMLIMIT` soft heap limit. Unset keeps the Go default; invalid values are logged and ignored. Documented in README and `wiki/operations.md`.
- O-3: Vite `manualChunks` splits the Svelte runtime and Tailwind packages into a separate `vendor` chunk.
- O-4: per-regime stall timeout resolver with a 120s free-tier budget; per-provider timeout and the global env override take precedence.

### Verification
- Each task ID was TDD-led: failing tests observed before implementation (`TestAddrCache*`, `TestParseMemoryLimit`, the manualChunks config test, `TestResolveStallTimeoutForRegime`), then green after the fix.
- `go vet ./...` and `go test ./... -count=1` green; `bun test src scripts` 939 pass; `bun run build` and `bun run ratchet:svelte` green (0 new svelte errors, 63 baseline).
- Build output contains separate `vendor-*.js` and `index-*.js` chunks.


## [v1.5.67] - 2026-11-30

### Added
- **MartLLM provider (`martllm`).** An OpenAI-compatible API at `https://api.martllm.com/v1/chat/completions`, Bearer key, routed through the shared OpenAI executor like SumoPod and AI/ML API. It shows up in the dashboard's API-key providers with eleven built-in chat models (`anthropic/claude-sonnet-5.5`, `google/gemini-3.8-flash`, `deepseek/deepseek-v4-flash`, `z-ai/glm-5.3`, …). **Check Latest Models** reads `https://api.martllm.com/v1/models`, which is public, so the list loads before a key is added.

  Nothing changes for existing connections: no default, combo or fallback was touched.

### Verification

- `go test -count=1 ./internal/providers/ ./internal/proxy/executor/ ./internal/handlers/dashboard/`: registry entry, transport, executor registration, catalogue and models-list URL (`TestAggregatorProviders/martllm`).
- `cd web && bun test src/lib/providers.test.ts`: catalog wiring and artwork.

### Added
- Added `TestFreeTierCatalogGuards` (G-1/G-2) that reads a JSON fixture generated from `web/src/lib/freeTierCatalog.ts` and asserts every `providerId` resolves in `KnownProviders`, and that a `providerId` may repeat only within one `poolKey`. This stops a catalog row from rendering a live counter that can never move, and stops headline double-counting.

### Verification
- Mutation proof (G-3): injecting a fixture row with `providerId: "this-provider-does-not-exist"` made the guard fail with `free-tier row ... has no KnownProviders entry`; restoring the fixture returned it to green.
- `go vet ./...` and `go test ./internal/... -count=1` green.

### Changed
- Removed the retired GitHub Models free-tier row from both catalogs. `models.github.ai` was retired upstream 2026-07-30 and now answers plain-text 200; the separate `github` Copilot registry entry is untouched.
- Added ten free-tier catalog rows for ported providers with source-contract evidence: CheapLLM, PowerTokens, AMD Radeon, Pollinations Direct, Kios API, IteraCompute, Silvr, Plugsky, Outcrawl and Meta Llama API. Rows without a published token cap show `unpublished` rather than a guessed number.
- Backend seed gained five matching `FreeTierBudget` rows (cheapllm, pollinations-direct, kiosapi, iteracompute, outcrawl) so `/api/free-tier/live` tracks the tiers whose source contract publishes a cap.
- `CATALOG_CURATED_AT` moved to 2026-11-30.

### Verification
- Computed headline via `combinedSteadyMonthlyTokens()`: 1,256,400,000 (1.3B) -> 1,878,496,000 (1.9B). Pool dedup unchanged; no double-count for shared wallets.
- `bun test src scripts` 938 pass after both catalog edits.
- All quota numbers come from `freellmapi/server/src/providers/<id>.ts` / `index.ts` or `omniroute/.../meta-llama/index.ts` comments cited inline in each row; no live authenticated claims.

### Changed
- Reorganized the `/free-tier` catalog table into four sections by reset regime (daily, monthly, one-off credit, keyless) with a per-section row count, so recurring capacity reads before one-off credits.
- Combined the Models and Regime columns into one chip column, added a small live-status dot per provider (green healthy, amber low, red exhausted, grey no live data), and clamped long notes to two lines with the full text in a `title` tooltip.
- Gave the headline card a subtle gradient accent using existing design tokens; no new UI dependency or hardcoded color.

### Verification
- Added Indonesian and Chinese translations for the four regime labels and the new section heading; no English-only strings.
- `bun test src scripts` 938 pass; `bun run ratchet:svelte` 0 new errors (63 baseline); `bun run build` green.
- Visual screenshots at 375/768/1280 px are not included: this environment has no browser session against the running dashboard, so the responsive claim is limited to the Tailwind breakpoint classes and the existing table guards.

### Fixed
- Refreshed the Nous model catalog to the live 2026-11-30 roster: `upstage/solar-mini4:free`, `stepfun/step-3.7-flash:free`, `tencent/hy4-flash:free`, `upstage/solar-mini-4-5`. Removed six models that now 404 upstream, which made Test Connection report a valid key as invalid (issue #36-style false negative).
- The Nous validation probe now uses the active free model `upstage/solar-mini4:free` instead of the retired `poolside/laguna-xs-2.1:free`.
- Declared capabilities for the two newly catalogued models from live `/v1/models` `top_provider` values: `tencent/hy4-flash:free` (1048576 context / 65536 output, vision) and `upstage/solar-mini-4-5` (524288 / 131072).

### Verification
- `TestNousCatalogAgainstLiveFixture` written first and observed red (six stale ids plus the old validation model absent from the live fixture), then green after the catalog and validation model were updated. The fixture is a manual probe of 410 models from 2026-11-30; the unit test never calls upstream.
- Existing Nous assertions in `aggregators_test.go`, `nous_test.go`, `connection_probe_test.go` and `validate_test.go` were updated to the exact live model ids/caps (no assertion weakened).
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass.
- Owner-gated live Test Connection with a real Nous key remains unverified; no credential was available. The probe-level evidence is that the old model 404s while the new one is present in the live catalogue.

### Added
- Ported eight OmniRoute free API gateways: `x5lab`, `maxai`, `chat-oripe`, `meta-llama`, `inner-ai`, `twinmind`, `promptql` and `deepai`.
- Four OpenAI-compatible chat lanes (`x5lab`, `maxai`, `chat-oripe`, `meta-llama`) are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors.
- `inner-ai`, `twinmind` and `promptql` need dedicated wire executors beyond OpenAI chat and stay hidden as catalog metadata. `deepai` is an image-only lane (`text2img`) with no chat executor.

### Verification
- `TestFreeProvidersBatch6` written first and observed red (all eight ids missing), then green after implementation. It also pins that `monsterapi` stays unported because `api.monsterapi.ai` does not resolve from this runner (UNVERIFIED, documented rather than ported blind).
- Provider count probe: `len(KnownProviders)` = 394 (baseline 340 + 54 ported, including dynamic voice lanes). Executor registrations rose from 282 to 317 (35 chat lanes).
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs taken from `cheaper-inference/OmniRoute` `open-sse/config/providers/registry/<id>/index.ts` at `release/v3.8.55`; no live credentials used.

### Added
- Ported three upstream-9Router gaps: `deeprelay`, `opendesign-go` and `qwencloud`. All are OpenAI-compatible chat lanes with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `qwencloud` uses the `qwencloudapi.com` host and stays distinct from the existing `qwen-cloud-token-plan` (aliyuncs.com) lane.
- Registered five dynamic voice lanes from FreeLLMAPI as media-only catalog rows: `rime`, `speechflow`, `typecast`, `freetts`, `roboflow`. Their endpoints and credentials are user-supplied per connection, so no hardcoded chat wire or executor was added. Dedicated native executors remain a separate architecture task outside this port.

### Verification
- `TestFreeProvidersBatch4And5` written first and observed red (all eight ids missing), then green after implementation. The test also pins that `qwencloud` and `qwen-cloud-token-plan` keep different BaseURLs.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass.
- Wire URLs taken from `decolua/9router` `open-sse/providers/registry/<id>.js` and `freellmapi/server/src/providers/<id>.ts` / `voice-gateways.ts`; no live credentials used.

### Added
- Ported fifteen batch-3 providers from FreeLLMAPI: `gizmo`, `nabh`, `nutrient`, `experiential`, `septor`, `apinex`, `blaze`, `plugsky`, `serpsearch`, `outcrawl`, `varosity`, `apify`, `speechify`, `sail`, and `jamai`.
- Eight OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. Plugsky was DOWN-RECHECK'd: `https://plugsky.com` answers 200 from this runner, so it is included.
- `serpsearch` and `outcrawl` are search-only lanes (`SearchURL` set, no chat executor); `varosity`, `apify` and `speechify` are media-only catalog rows. `sail` (Responses polling) and `jamai` (project:token credential) stay hidden until dedicated executors exist.
- Placeholder artwork ships for all fifteen ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch3` written first and observed red (all ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.

### Added
- Ported sixteen mid-capacity gateways from FreeLLMAPI: `blockrun`, `inferbase`, `kenari`, `kiosapi`, `llmtr`, `lucidity`, `meldport`, `novai`, `silvr`, `waterfall`, `iteracompute`, `dreamprompting`, `simplellm`, `zro`, `clod`, and `aclide`.
- Fifteen OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `aclide` speaks the OpenAI Responses wire and stays hidden until a Responses executor exists.
- Placeholder artwork ships for all sixteen ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch2` written first and observed red (all sixteen ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.

### Added
- Ported six high-capacity providers from FreeLLMAPI: `cheapllm`, `powertokens`, `radeon`, `pollinations-direct`, `moondream`, and `puter`.
- Five OpenAI-compatible chat lanes are registered with wire configs, catalog metadata, aliases, model seeds and `ForwardOpenAI` executors. `pollinations-direct` uses the official `gen.pollinations.ai` endpoint and leaves the existing `g4f-pollinations` lane untouched.
- `puter` is registered as hidden: its native `/drivers/call` protocol needs a dedicated executor, so it is not advertized as a chat lane until that exists. Placeholder artwork ships for all six ids so the catalog artwork guard stays green.

### Verification
- `TestFreeProvidersBatch1` written first and observed red (all six ids missing from `KnownProviders`), then green after implementation.
- `go vet ./...` and `go test ./internal/... -count=1` green; `bun test src scripts` 938 pass, `bun run build` and `bun run ratchet:svelte` green.
- Wire URLs and quirks taken from `freellmapi/server/src/providers/<id>.ts` and `server/src/providers/index.ts`; no live credentials used.

### Fixed
- The changelog-fragment job now exempts every conventional `chore` title, including Dependabot's `chore(deps):` bumps. Previously the `chore:*` glob missed `chore(deps):`, so every Dependabot PR failed the fragment check and could not be merged even after a title rename or a re-run with the old event payload.

### Verification
- Shell pattern check: `chore(deps): bump ...`, `chore: release ...`, and `[ImgBot] ...` match the exemption; `feat: ...` still requires a fragment.
- `actionlint` clean on `.github/workflows/ci.yml`.

### Fixed
- The Connect an AI client card now sends a `model` field and offers a model input. OpenCode requires a model id, so the form refuses to submit an empty one instead of writing `"models": {"": {"name": ""}}` (issue #36).
- Added `clientconfig.ModelRequiredAdapter` and implemented it on the OpenCode adapter. The connect endpoint returns 422 with an actionable message when a model-requiring adapter gets no model.
- `opencodeApplyEdits` now returns an error for an empty model, so the CLI path cannot write an empty provider models entry either.

### Verification
- `TestOpenCodeRequiresModel` and `TestOpenCodePlanRejectsEmptyModel` pin the adapter guard and confirm no config file is created.
- `TestHandleConnectClientOpenCodeRequiresModel` pins the 422 response; `TestHandleConnectClientOpenCodeWithModelShowsEdits` pins the dry-run edits with the chosen model.
- Full `tools/p1_gate.sh`, svelte ratchet and oxlint green.


All notable changes to **9RouterX** are documented in this file. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Release history up to the fork point is archived in the upstream repo's
[CHANGELOG.md](https://github.com/luqman-v1/9router-go/blob/main/CHANGELOG.md).

## [v1.5.66] - 2026-11-30

### Added
- **Simplified Chinese (`zh`) joins the dashboard locale set.** `web/src/locales/zh.json`
  carries all **1,456** keys the existing catalogue defines, so every string that
  already renders through `t()` switches over — nothing is left falling back to
  English on a locale that claims to be complete.

  The catalogue is keyed by the English source text, which is what made this a
  one-file addition: no component had to change, and a key that is missing from
  another language still falls back safely.

  Two supporting edits in `web/src/lib/i18n.svelte.ts`: `Locale` gains `'zh'`,
  `SUPPORTED_LOCALES` gains the `简体中文 / 🇨🇳` entry, and the two hand-written
  `saved === 'en' || saved === 'id'` checks became an `isLocale` guard over a
  `LOCALES` list. Without that guard, adding a third locale meant remembering to
  widen three separate comparisons, and a stored `zh` would have been silently
  discarded on the next load.

- The settings hint read `(id / en / zh / ja)` while only two locales existed.
  It now reads `(en / id / zh)`: `ja` has no catalogue, and the order matches
  `SUPPORTED_LOCALES` rather than the order they were written in.

### Not in this change

`ja` remains untranslated. Roughly 1,300 rendered strings still have no `t()`
wrapper at all — the catalogue is complete, but only 71 call sites are wired
today, so switching to Chinese translates those 71 and leaves the rest in
English. Extending the wrappers is the next batch.

### Verification

- `bun run build` — success; 2,630 KB pre-compressed to 618 KB brotli.
  `简体中文` and the translated button labels are present in
  `dist/assets/index-*.js`.
- `bun run ratchet:svelte` — **0 unresolved identifiers, 71 errors (baseline 71)**.
  Neither `i18n.svelte.ts` nor `zh.json` contributes a new diagnostic.
- Key parity checked mechanically against `id.json`: 1,456 expected, 1,456
  present, 0 missing, 0 extra, 0 duplicate. Every `{placeholder}` in a key also
  appears in its translation (0 mismatches).
- 39 values are deliberately identical to their key — brand and protocol names
  (`Claude`, `GitHub`, `OAuth`, `MITM`, `SSE URL`, `npx 9router`, the
  `kiro://…` callback example). They are not mistranslations and are expected to
  read the same in both languages.

### Fixed
- **Xiaomi Token Plan connections created with a non-default region were routed to the wrong host and answered `401 Invalid API Key` for a valid key.** The registry names one origin (`token-plan-sgp`), and the dashboard's connection probe already resolved the full region map — but the chat lane read only the registry, so a connection stored with `region: cn` was probed against `token-plan-cn` by **Test connection** and then chat-routed to Singapore. The visible symptom was a connection that passed its own test and failed every real request.

  The region table moved to `internal/providers/xiaomi_tokenplan.go` and is now the single source for both lanes: `getProviderConfig` resolves the chat origin from the connection's `providerSpecificData.region`, and `validate.go` references the same map instead of keeping a second copy. An operator-supplied `baseUrl` still wins.

  Unknown or empty regions fall back to `sgp`, which is what the registry already named, so an unconfigured connection keeps the behaviour it had.

  Also normalised on the way: `CN`, ` cn ` and `cn` resolve identically; a non-string `region` is ignored rather than crashing the type assertion.

### Verification

- `go build ./...`, `go vet ./internal/providers/ ./internal/handlers/chat/`.
- `go test ./internal/providers/ -run XiaomiTokenplan` — 10 cases: each region, case and whitespace normalisation, unknown and empty fallback, the chat route carrying exactly one `/v1`, the registry entry matching the default region, and `XiaomiTokenplanRegionOf` over a nil map, an absent key, a string and a non-string.
- `go test ./internal/handlers/dashboard/` and `./internal/handlers/chat/` — both pass.
- Live check against a real deployment: the connection's log line changed from
  `forward to https://token-plan-sgp.xiaomimimo.com/v1/chat/completions` (401) to
  `forward to https://token-plan-cn.xiaomimimo.com/v1/chat/completions`, and the same request then completed.

### Not in this change

The `xiaomi-tokenplan` / `xmtp` model lists in `registry_models.go` still name `mimo-v2.5-pro`, `mimo-v2.5`, `mimo-v2-pro` and `mimo-v2-omni`, which the upstream now rejects with `400 Unsupported model`. `mimo-v2.6-pro` works. That is a separate data fix — bundled here it would make the diff look like a model-catalog update and hide the routing bug being repaired.

### Fixed
- Daily usage windows (7d/30d/60d/all) are aggregated from raw history through the window cache instead of re-reading and JSON-unmarshalling every usageDaily row on each poll; the aggregate is built once, advanced by delta, and rebuilt when the rollup changes. A rollup-only change can no longer stack on top of the history fold, and daily breakdowns now carry LastUsed timestamps.
- The daily chart, burn rate, cache-hit totals, Details-tab page count, prompt-cache analytics and compression summary are served from cached aggregates advanced by watermarks, so repeated dashboard reads stop rescanning the ledger. The lifetime token-quota spend was deliberately NOT cached: a short TTL broke issue #365's contract that an exhausted key is refused on the very next request (integration test observed 200 where 403 was required). The EXPLAIN QUERY PLAN test pinning the index-served OR-of-three query is kept; the caching attempt was reverted. Unknown periods fall back to 24h on both resolvers, and response labels report the window actually served.
- The Overview slows its polls to 15s/60s on periods of a week or more and caps the breakdown table at 200 rendered rows with a Show more control, keeping the existing merge semantics.

### Validation
- `tools/p1_gate.sh FULL_SERIAL_GATE_USAGE`: go build, vet, `go test ./... -count=1`, `bun test src scripts` (933 pass), `bun run build`, svelte-check ratchet (63 = baseline).
- Uncapped `golangci-lint --new-from-rev=origin/main --max-same-issues=0 --max-issues-per-linter=0`: 0 issues.
- Regression tests cover daily cache hit/advance/rewind and rollup invalidation, the one-scan-per-entry chart, resolver parity, LastUsed, the error-count delta, analytics parity and advance, the burn-rate delta, the EXPLAIN plan for the quota spend, the Details count watermark, frontend pacing and the render cap. The quota TTL cache was reverted after the integration suite caught the stale-spend refusal bug.
- On a 50k-row ledger, cached polls measured ~10ms (30d), ~12ms (60d), ~20ms (all) in isolation; loaded full-suite runs reached 33-49ms for `all` and missed the absolute 20ms target there. The handover reports the miss with numbers; the aggregate fold itself fell from 100-480ms to under a millisecond.

# Unifically aggregator provider
Add the isolated `unifically` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI passthrough aggregator over `api.unifically.com/v1/chat/completions` with no pinned static models — the live `/v1/models?category=llm` catalog feeds the list. Verified live 2026-11-27: the catalog answers with a structured "API key is required" error before a key, so the notice says the catalog requires the key. The pin ships no artwork asset, so `web/public/providers/unifically.png` is a 128x128 glyph from the pinned textIcon `UNI` and `#10B981`. Verification: offline wiring fixtures pin metadata, config, the passthrough-only catalog and executor registration, plus frontend metadata/glyph assertions. No live authenticated inference was performed.

# UncloseAI free anonymous provider
Add the isolated `uncloseai` provider, alias `unc`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a free OpenAI-compatible lane over `hermes.ai.unturf.com/v1/chat/completions` where the API accepts any non-empty key for identification, so auth stays optional and a saved key is sent while an anonymous request is still attempted. Live probe 2026-11-27 found the public beta closed (`401 public_beta_closed`, key registration shut), so the notice states that status instead of advertising keyless access; existing keys keep working. The rotating roster keeps the pinned snapshot `turboderp/Qwen3.8-27B-exl3` with the live `/v1/models` fetcher feeding refreshes, the 65536 window rides the model basename so rotated ids keep the vLLM `max_model_len` budget until discovery overrides, and emulated tool calling is documented rather than advertised as native. The pin ships no artwork asset, so `web/public/providers/uncloseai.png` is a 128x128 "U" glyph on `#43A047` sampled from the live site. Verification: offline wiring fixtures pin metadata, optional-auth config, catalog and alias round-trip, plus frontend metadata/model/glyph assertions. No live inference or login validation was performed.

# Udio music generation native lane
Add the isolated `udio` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a session-cookie music lane on the pinned `https://www.udio.com/api/generate-proxy` POST with `{prompt, samplerOptions:{seed:-1}}`, followed by bounded `/api/songs` polling for finished `song_path` values and a guarded audio download. The Basic API-key path is not used; the cookie comes from the connection API key or `providerSpecificData.cookie`. Polling stops after 300 seconds, audio downloads cap at 50 MiB with at most three redirects, and every hop passes the router's SSRF guard with loopback only under the existing operator switches. The reply is folded into the router's OpenAI music shape `{created, data:[{b64_json, format:"mp3"}]}`. Artwork is rasterized from the genuine pinned `udio.svg`. Verification: offline helper tests pin default/status/audio URL derivation, cookie resolution, guarded download and metadata-block refusal, plus frontend registry/model/artwork assertions. No live provider, login or quota validation was performed.

# TokenReply aggregator provider
Add the isolated `tokenreply` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI passthrough aggregator over `api.tokenreply.com/v1/chat/completions` with no pinned static models — the live `/v1/models` catalog feeds the list. Verified live 2026-11-27: the catalog answers with a structured "Token not provided" error before a key, so the notice says the catalog requires the key and carries the pinned free-tier note (free-tagged models have model- and campaign-specific daily limits; no fixed global free quota is published). The pin ships no artwork asset, so `web/public/providers/tokenreply.png` is a 128x128 glyph from the pinned textIcon `TR` and `#3B82F6`. Verification: offline wiring fixtures pin metadata, config, the passthrough-only catalog and executor registration, plus frontend metadata/glyph assertions. No live authenticated inference was performed.

# Token Market aggregator provider
Add the isolated `tokenmarket` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI passthrough aggregator over `api.tokensmarket.ai/v1/chat/completions` with no pinned static models — the live `/v1/models` catalog feeds the list. Verified live 2026-11-27: the pinned modelsUrl host (`www.tokensmarket.ai`) answers 404 while the pinned chat host (`api.tokensmarket.ai`) answers the catalog with a structured 401 before a key, so the fetcher points at the chat host and the notice says the catalog requires the key. The pin ships no artwork asset, so `web/public/providers/tokenmarket.png` is a 128x128 glyph from the pinned textIcon `TM` and `#2563EB`. Verification: offline wiring fixtures pin metadata, config, the passthrough-only catalog and executor registration, plus frontend metadata/glyph assertions. No live authenticated inference was performed.

# Token Kiosk gateway provider
Add the isolated `token-kiosk` provider, alias `tk`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a fully OpenAI-compatible Bearer gateway over `agent-router.gaib.ai/v1/chat/completions`. The pinned snapshot lists five models (`claude-3-5-sonnet`, `deepseek-v3`, `deepseek-r1`, `kimi-k1.5`, `minimax-m6`); the live `/v1/models` catalog is wired as the models fetcher and was verified answering on 2026-11-27. The pin ships no artwork asset, so `web/public/providers/token-kiosk.png` is a 128x128 glyph from the pinned textIcon `TKI` and `#6366F1`. Verification: offline wiring fixtures pin metadata, config, catalog and alias round-trip, plus frontend metadata/model/glyph assertions. No live authenticated inference was performed.

# Tencent AI Studio web-chat native provider
Add the isolated `tencent-aistudio-web` provider, alias `tasw`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the free web-session chat lane on a Tencent AI Studio Cookie. The executor maps `hy3-g` and `hunyuan-default` to `HunyuanDefault`, `hunyuan-3d` to `Hunyuan3D`, strips any `Cookie:` input prefix and posts `{model,messages}` to `/api/chat/<mapped>` with Cookie, Origin, Referer and a browser User-Agent. No API key or OAuth is used, and OpenAI/Responses/Claude request shapes are translated before the hop. Artwork is rasterized from the genuine pinned `tencent.svg`. Verification: offline fixtures pin the model map, exact chat path and header set, plus frontend three-model metadata and artwork assertions. No live provider, login or quota validation was performed.

# SYNTX.ai native provider
Add the isolated `syntx` provider, alias `stx`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the unofficial Bearer-JWT chat lane using create-chat, generate and stream URLs. OpenAI messages are flattened into labeled text; the pinned fallback catalog provides 34 models and their `ai_name`/thinking flags. The executor creates a text chat, posts the generate body with `chat_uuid`, `model`, `thinking` and native tools disabled, validates the returned stream host against the pinned SSE origin or the configured host, then folds `content` and `usage_final` events into OpenAI SSE/completion frames. Image upload, session rollover and native tool execution are deliberately not fabricated. Pin ships no artwork asset, so `web/public/providers/syntx.png` is a 128x128 glyph generated from pinned `textIcon "SX"` and `#FF4D00`. Verification: offline create/generate/stream fixtures and frontend metadata/catalog/glyph assertions. No live provider, login or quota validation was performed.

# Snowflake Cortex provider
Add the isolated `snowflake` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI lane routed to the Cortex inference endpoint. The URL normalization is ported verbatim from the pinned executor (`<account>/api/v2/cortex/inference:complete`, stripping pasted `/api/v2` or `inference:complete` suffixes), and the credential classification matches the pinned header test: a `pat/` prefixed PROGRAMMATIC ACCESS TOKEN has its prefix stripped and advertises `X-Snowflake-Authorization-Token-Type: PROGRAMMATIC_ACCESS_TOKEN`, while any other token is sent as a `KEYPAIR_JWT`. The pinned provider baseUrl is an `{account}` placeholder, so the executor resolves the connection Base URL and refuses the placeholder or a missing credential with actionable 400/401 responses before any payload is built. The pinned catalog lists four Cortex models (`llama3.1-70b`, `llama3.3-70b`, `deepseek-r1`, `claude-3-5-sonnet`); availability follows the account. Artwork renders the pin-shipped `public/providers/snowflake.svg` mark to 128px. Verification: offline fixtures pin the missing-URL/placeholder 400s, missing-credential 401, the exact `inference:complete` path, both token classifications, body passthrough and reply, plus frontend metadata/model/artwork assertions. No live account inference was performed.

# Replicate native API
Add the isolated `replicate` API-key provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, with two curated models (`meta/meta-llama-3-70b-instruct`, `mistralai/mistral-7b-instruct-v0.2`) and a native prediction executor. Rebuild Chat Completions messages into Replicate's labelled prompt, post official models to `/models/{owner}/{name}/predictions` and pinned versions to `/predictions` with a `version` field, and preserve upstream status and `Retry-After` on API failures. Relay Replicate's native `output`/`error`/`done` events into OpenAI SSE chunks without sending credentials to the stream host, or poll same-origin `urls.get` at 1s up to 120s with best-effort cancel on timeout. Artwork is a genuine 128x128 PNG rasterized from the pinned `public/providers/replicate.svg` (523 bytes, SHA-256 `e4d632d92e7ca776e8cc6b895d25393a43bd28053913d62b00b3a3714e275d62`). Video stays unimplemented: the upstream `videoRegistry` marks it unsupported even though the display lists `llm+video`. Verification: offline `httptest` fixtures cover POST path/body/headers, versioned models, non-stream output/usage, native stream relay, synthesized streams, model/no-user 400s, upstream 401/429 status preservation, polling terminal states, foreign polling/stream URLs, and timeout cancel; targeted Go and web tests pass. No live provider, login or quota validation was performed.

# Poe API-key native provider
Add the isolated `poe` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the documented API-key gateway on `https://api.poe.com/v1`, distinct from the unported web-cookie `poe-web` GraphQL lane. One Bearer key serves the pinned Chat Completions, Responses and Claude-only Messages surfaces; the lane follows the caller's format and the model's pinned target, so `claude-opus-4.8` alone goes to `/messages`, Responses clients go to `/responses`, and `gpt-5.2`/`gemini-3.0-pro` stay on `/chat/completions`. Operator base URLs are normalized onto the `/v1` root before the lane suffix is appended, and Responses callers on the chat lane are converted through the router bridge. The Messages lane adds `anthropic-version: 2023-06-01` and reuses the existing Claude Messages shaper/translator. Artwork is rasterized from the genuine pinned `poe.svg` at 128x128/2927B. Verification: offline httptest fixtures pin chat and Messages paths, Bearer auth, lane selection, base normalization and Claude response translation, plus frontend registry/model/artwork assertions. No live provider, login or quota validation was performed.

# OpenCode CLI Server native provider
Add the isolated `opencode-server` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, with alias `ocs`, display name "OpenCode CLI Server", terminal icon, amber `#F59E0B`, and the six pinned bare model ids (`big-pickle`, `space-bunny-free`, `muse-spark-1.3-contributor-free`, `nemotron-3-ultra-free`, `mimo-v2.6-flash-free`, `deepseek-v4.1-flash-free`). The registry's apikey/bearer hint conflicts with PROVIDER_REFERENCE.md and the executor, so this lane is keyless and never sends `Authorization`, `x-api-key` or gateway static headers. Its endpoint precedence is `OPENCODE_SERVER_URL`, dashboard `opencode_server_url`, then `http://127.0.0.1:4096`; the connection override stays a bare service root instead of acquiring `/chat/completions`. The executor owns health gating (`/global/health`, v2 rejection with 501, `/api/provider` probe), a 60s `/config/providers` catalog with bare ids, first-provider-wins resolution, free cost zero and unknown-model 404, plus the `/session`, `/session/{id}/message`, `/prompt_async`, `/abort` and `DELETE` lifecycle. Streaming uses one shared `/event` bus with `server.connected` readiness, no replay, sessionID and assistant messageID filtering, text/reasoning deltas, one-shot tool buffers, usage, `session.error`, `session.idle` and `[DONE]`; Responses clients receive `response.created`, `output_text.delta`, `reasoning_summary_text.delta`, `output_item.done` and `response.completed`. Requests flatten turns into `[system]/[user]/[assistant]/[tool]` text with `tools:{}`, parse the tool envelope back into `tool_calls`, and attach file parts only for inline data or public HTTPS URLs. The pin ships no artwork: `web/public/providers/opencode-server.png` is a 128x128 glyph generated only from pinned `textIcon` "OC" and color `#F59E0B`, not an unverified historical asset or another provider's mark. Verification: offline `httptest` fixtures cover health v1/v2 probe, catalog TTL and free cost, endpoint precedence, session creation, blocking message body and cleanup, streaming readiness/deltas/tool/idle/[DONE], Response frames, session errors, credential isolation, file-part SSRF guard, abort/delete and unknown-model 404. No live `opencode serve`, liveness check, login or quota validation was performed.

# 1min.ai native provider
Add the isolated `oneminai` provider, alias `1min`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a proprietary `UNIFY_CHAT_WITH_AI` POST with an `API-KEY` header and one `promptObject.prompt` string instead of OpenAI `messages`. OpenAI, Responses and Claude inputs are flattened into labeled `System/User/Assistant` lines; unsupported pinned parameters (`tools`, `tool_choice`, `functions`, `function_call`, `response_format`) are not forwarded. Streaming requests use `?isStreaming=true` and map upstream `event: content|done|error` frames into OpenAI SSE chunks; non-streaming replies join `aiRecord.aiRecordDetail.resultObject` strings and report zero usage because the upstream publishes none. Pin ships no artwork asset, so `web/public/providers/oneminai.png` is a 128x128 glyph generated from pinned `textIcon "1M"` and `#6366F1`. Verification: offline prompt/error and request fixtures pin the payload, header, path and parameter filtering, plus frontend metadata/model/glyph assertions. No live provider, login or quota validation was performed.

# NoTrack Web native provider
Add the isolated `notrack-web` provider, alias `ntw`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the free session-cookie chat lane on `https://notrack.ai/api/dispatch`. The executor normalizes the pasted Cookie header to uid/si_usr_id/si_ses_id plus optional nt_session, flattens OpenAI messages into the pinned role-tagged input with a bounded 3800-character cap and tool protocol, adds the browser Origin/Referer/User-Agent headers, and folds upstream JSONL `thinking`/`delta`/`message` events into OpenAI SSE chunks or one completion. `<tool_call>` envelopes become OpenAI tool calls, and CJK-aware token estimates are reported as usage. Artwork is rasterized from the genuine pinned `notrack-web.svg`. Verification: offline fixtures pin cookie normalization, dispatch payload/headers, JSONL delta folding and frontend metadata/model/artwork assertions. No live provider, login or quota validation was performed.

# NLP Cloud native provider
Add the isolated `nlpcloud` provider, alias `nlpc`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the proprietary chatbot API on `https://api.nlpcloud.io/v1/gpu/<model>/chatbot` with `Authorization: Token <key>`, not a generic OpenAI chat lane. OpenAI messages are converted into last-user `input`, joined system/developer `context` and prior user/assistant `history` pairs, with temperature and top_p preserved; temperature/top_p keys not supplied are omitted. Responses and Claude clients are translated to the chat shape before conversion. Upstream JSON `response` is folded into an OpenAI completion with bounded, estimated usage; upstream SSE deltas and JSON-only streaming replies are folded into OpenAI SSE chunks before the router's Responses/Claude bridges run. Connection base URLs normalize away an already-included model/chatbot suffix. Pin ships no artwork asset, so `web/public/providers/nlpcloud.png` is a 128x128/2867B glyph generated only from pinned `textIcon "NLPC"` and `#2196F3`. Verification: offline httptest fixtures pin Token auth, endpoint path, input/context/history payload, SSE delta translation, base normalization and frontend metadata/catalog/artwork assertions. No live provider, login or quota validation was performed.

# Moonshot native API

Add the isolated `moonshot` API-key provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, with six curated Kimi models and the native Chat Completions endpoint. Preserve strict K3.1 effort rejection semantics, family-specific thinking and token limits, tool schemas and result names, authentic reasoning, video input, and partial assistant prefixes. Reuse the existing Claude and Responses client bridges and flat cached-token usage mapping. The Kimi Code providers and their credentials remain separate; artwork shares only the existing Kimi brand mark. No live provider or quota validation was performed.

# Leonardo native image API
Add the isolated `leonardo` API-key image provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, with alias `leo` and the two curated image models `phoenix` and `sdxl`. The catalog carries API root `https://cloud.leonardo.ai/api/rest/v1` and native `ImageURL` `https://cloud.leonardo.ai/api/rest/v1/generations`; the media lane POSTs to `ImageURL` with `Content-Type: application/json` and `Authorization: Bearer <key>` and sends only `modelId`, `prompt`, `width`, `height` and `num_images: 1`. Catalog ids map to the pinned platform UUIDs, raw UUIDs pass through, empty model defaults to `phoenix`, and size resolves as explicit width/height > `size` > 1024. Non-2xx POST status and raw text are preserved; a missing `sdGenerationJob.generationId` answers 502. The lane polls `<generationsURL>/<generationId>` with bearer auth only at 5s intervals until the pinned 300s deadline, maps `generations_by_pk || status` COMPLETE/FAILED to download/502 and timeout to 504, and downloads the first result URL with no headers, a 25MiB/60s cap, three guarded redirect hops and public-HTTPS/SSRF checks. Output is the flat OpenAI image shape `{created, data:[{b64_json}]}` with exactly one image; no `n`, seed, negative prompt, style, image input, usage or SSE fields are forwarded or fabricated. Cloudflare `@cf/leonardo/*` model IDs stay on their native Cloudflare lane. The pin ships no artwork: `web/public/providers/leonardo.png` is a 128x128 glyph generated only from pinned `textIcon` "LE" and color `#8B5CF6`, not an unverified historical asset or another provider's mark. Verification: offline `httptest` fixtures cover POST path/body/headers, UUID mapping, size precedence, single flat `b64_json`, missing id, raw 401/429, poll COMPLETE/FAILED/timeout, same-origin polling with no credential leak to the download host, redirect re-guard, byte cap and alias/model/artwork metadata; targeted Go and web gates passed. No live provider, login or quota validation was performed.

# Keenable web search/fetch provider
Add the isolated `keenable` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: public and optional-keyed web search/fetch routes on `https://api.keenable.ai`. The registry declares no chat model; it carries the API-key and public fetch/search URLs, GET/POST methods and the mandatory `X-Keenable-Title` header. Go helpers pin the public/keyed route split and URL encoding for fetch targets and search queries; the key only lifts per-IP rate limits and is never sent to the public routes. Pin ships no artwork asset, so `web/public/providers/keenable.png` is a 128x128 glyph from the provider's `KE` mark and `#06B6D4`. Verification: offline route-split fixtures and frontend metadata/artwork assertions. No live provider, login or quota validation was performed.

# Ideogram native image API
Add the isolated `ideogram` API-key image provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, with alias `ideo` and the two curated models `V_3` and `V_2A`. The native media lane POSTs to the pinned image endpoint `https://api.ideogram.ai/generate` (stored as `ImageURL`; the catalog `BaseURL` is the bare API root) with `Content-Type: application/json`, an `Api-Key` header and only `prompt`, `aspect_ratio: ASPECT_16_9` and `model` (default `V_3`); non-2xx upstream status and raw text are preserved, empty results answer 502, and the first returned URL is downloaded under a 25MiB/60s cap before being emitted as an OpenAI image with `b64_json`. Result downloads re-run the dispatch URL guard on every hop and carry no credentials. No size, seed, style, `n`, polling, SSE or usage fields are forwarded or fabricated. The pin ships no artwork: `web/public/providers/ideogram.png` is a 128x128 glyph generated solely from the pinned `textIcon` "ID" and color `#EC4899`, not from an unverified historical asset. Verification: offline `httptest` fixtures cover request path/body/headers, model default and alias, raw upstream errors, empty data, download failure, byte cap, credential isolation and the URL guard; targeted Go and web tests pass. No live provider, login or quota validation was performed.

# HuggingChat session-cookie native provider
Add the isolated `huggingchat` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the free Hugging Face chat lane on a session cookie. The executor normalizes the cookie, creates a `/chat/conversation` with the selected model and optional system `preprompt`, reads `rootMessageId` from `/chat/api/v2/conversations/{id}`, merges refreshed `Set-Cookie` values, then posts a multipart `data` envelope (`inputs`, `is_retry`, `is_continue`, `generationId`, MCP lists, `timezone`, `id`). The JSONL reply's `stream`, `reasoning`, `finalAnswer` and terminal `status` events are folded into OpenAI SSE chunks and a single non-streaming completion; `finalAnswer` is suppressed when tokens already streamed to prevent duplication. Tool-call events are not fabricated. Pin ships a genuine SVG, rasterized to the task's 128px PNG. Verification: offline fixtures pin cookie normalization, conversation creation/lookup, multipart fields, JSONL-to-OpenAI folding and duplicate suppression, plus frontend 24-model metadata and artwork assertions. No live provider, login or quota validation was performed.

# Haiper image and video native provider
Add the isolated `haiper` provider, alias `hp`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: `HAIPER_KEY` job submission on `/v1/jobs/gen2/text2image` and `/v1/jobs/gen2/text2video` with bounded `/v1/jobs/{job_id}` polling. Image requests send the prompt and an aspect ratio (default `16:9`); video requests pin duration 4 and `16:9`. Terminal `completed`/`succeeded` jobs download `creation_url` or the nested image/video URL through the router's guarded, bounded media downloader and return OpenAI-shaped `{created,data:[{b64_json,format}]}` with `png` or `mp4`. A 300-second deadline, 5-second poll and explicit failed-job status prevent an unbounded wait. Pin ships no artwork asset, so `web/public/providers/haiper.png` is a 128x128 glyph generated from pinned `textIcon "HP"` and `#6366F1`. Verification: offline endpoint, status-header and SSRF-guard fixtures, plus frontend registry/model/glyph assertions. No live provider, login or quota validation was performed.

# Gitlawb Opengateway GMI Cloud provider
Add the isolated `gitlawb-gmi` provider, alias `glb-gmi`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer OpenAI passthrough gateway carrying the pinned OpenClaude identification headers and a 40-model passthrough catalog with per-model context/output limits ported verbatim into the token-limits table (basename-keyed so rotated org prefixes keep the numbers). Verified live 2026-11-28: the bare lane prefix (`/v1/gmi-cloud`) answers "Not found. Use POST /v1/chat/completions." while the suffixed route (`/v1/gmi-cloud/chat/completions`) reaches authentication and answers "Invalid API key" for a test credential, so the config pins the suffixed chat route. Artwork shares the existing Gitlawb brand mark (same-family rule) at 128px. Verification: offline wiring fixtures pin metadata, config with the verified chat path, the 40-model catalog and alias round-trip, plus frontend metadata/catalog/artwork assertions. No live authenticated inference was performed.

# GigaChat token-exchange native provider
Add the isolated `gigachat` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the OpenAI-compatible chat lane on `https://gigachat.devices.sberbank.ru/api/v1` that requires a short-lived Bearer token. The stored Basic credential is exchanged at the pinned Sber OAuth endpoint with `scope=GIGACHAT_API_PERS`, a fresh `RqUID` per exchange and a form body, and the resulting `access_token`/`tok` is cached by credential hash until 60 seconds before expiry; a supplied fresh access token is reused. Only the Bearer token is sent to the chat endpoint — the Basic key never leaves the token exchange. Scope and auth URL may be overridden per connection. Pin ships no artwork asset, so `web/public/providers/gigachat.png` is a 128x128 glyph generated from pinned `textIcon "GC"` and `#10B981`. Verification: offline httptest fixtures pin Basic/form/RqUID token exchange, Bearer chat auth and cache reuse across two requests, plus frontend metadata/catalog/glyph assertions. No live provider, login or quota validation was performed.

# FriendliAI serverless provider
Add the isolated `friendliai` provider, alias `friendli`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI passthrough over `api.friendli.ai/serverless/v1/chat/completions`. The pin carries the upstream #5430 finding that an `flp_*` serverless token is refused with 403 on the `/dedicated` path while the serverless path accepts it, so the notice tells users to keep the serverless base URL. The pinned snapshot lists the `meta-llama-3.1` 70B/8B pair; the live `/serverless/v1/models` catalog is wired as the models fetcher and was verified answering the public catalog on 2026-11-27. Artwork renders the pin-shipped `public/providers/friendli.svg` mark to 128px. Verification: offline wiring fixtures pin metadata, config, catalog and alias round-trip, plus frontend metadata/model/artwork assertions. No live authenticated inference was performed.

# Databricks Model Serving provider
Add the isolated `databricks` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI lane whose requests go to `<workspace>/serving-endpoints/chat/completions`, the join rule pinned by upstream's executor-default unit test. The pinned provider baseUrl is a placeholder workspace (`adb-0000000000000000.0`) that no real account answers — upstream's own dashboard example swaps in the workspace host — so the executor resolves the connection Base URL, refuses the placeholder or an empty URL with an actionable 400 before any payload is built, and delegates to the shared OpenAI forwarder otherwise. The pinned catalog lists four serving models (`databricks-gpt-5`, `databricks-meta-llama-3-3-70b-instruct`, `databricks-claude-sonnet-4`, `databricks-gemini-2-5-pro`); model availability follows the serving endpoints created in the workspace. Artwork is the 128px databricks.com favicon mark. Verification: offline fixtures pin the missing-URL and placeholder 400s, the exact `/serving-endpoints/chat/completions` path, Bearer auth, body passthrough and reply, plus frontend metadata/model/artwork assertions. No live workspace inference was performed.

# Conol web-chat native provider
Add the isolated `conol-web` provider, alias `cnl`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the experimental session-cookie chat lane on `/api/sessions`. The executor normalizes the `__Secure-better-auth.session_token` cookie, creates an empty session, pins preset → model → effort in that order, submits the latest user turn, then polls cumulative NDJSON updates until the `done` event and folds staged/assistant/stream text into OpenAI frames. Model suffix effort is clamped onto the pinned per-model ladder. Image upload and persisted session bindings are deliberately not fabricated. Pin ships no artwork asset, so `web/public/providers/conol-web.png` is a 128x128 glyph generated from pinned `textIcon "CO"` and `#F6C945`. Verification: offline session/model/submit/stream fixtures and frontend fallback-model/glyph assertions. No live provider, login or quota validation was performed.

# Command Code Provider API (GOAT) native provider
Add the isolated `commandcode-goat` provider, alias `cmc-goat`, from pinned go9r `0cce071088d2c91aca8743440ff09cf0252968d1`: the documented Command Code Provider API on one Bearer key, distinct from legacy `commandcode`/`cmc` and its CLI `/alpha/generate` spoofing. The 97-model feed snapshot `2026-11-11` carries each id's declared lane: twelve Claude ids to `/provider/v1/messages`, the remaining 85 to `/provider/v1/chat/completions`, with Responses clients bridged through the router and the `/provider/v1/responses` lane retained for future ids that target it. Prefix and thinking-suffix stripping, null/empty chat content repair, `x-cmd-zdr: 1` opt-in, Anthropic tool/session shaping and streaming/non-streaming response translation are ported with the pinned algorithms; `typesafe/jev` remains a `/provider/v1/systemone` decision model through the existing config URL. No CLI identity headers are sent and no other Command Code lane changes. Artwork is the genuine pinned 128×128/9335B provider PNG, not a generated substitute. Verification: pinned provider/executor/sanitizer tests plus frontend registry, 97-model, lane-count and artwork assertions. No live provider, login or quota validation was performed.

# Command Code Provider API native lane
Add the isolated `command-code` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`, alias `cmd`, display name "Command Code", terminal icon, color `#111827`, and all 22 pinned Provider API model ids. Bearer API-key requests go to the pinned `https://api.commandcode.ai/provider/v1/chat/completions`; the six `targetFormat:"claude"` models go to `/provider/v1/messages` with `anthropic-version: 2023-06-01`, with OpenAI chat bodies converted through the existing Claude Messages shaper and Claude replies translated back. A client-supplied output cap is clamped to 200000, a missing or non-positive cap uses the pinned reasoning-safe 16384 default, and model ids are normalized only for the two documented bare `mimo-v2.5` aliases. Responses clients are translated to the Chat surface through the router's Responses bridge; the pin's separate `/provider/v1/responses` route and the CLI `/alpha/generate` fallback are deliberately not used, so no CLI impersonation headers are emitted. No credential is sent to any other lane and no `cmc`/`commandcode` behavior changes. Pin ships no artwork, so `web/public/providers/command-code.png` is a 128x128/3027B glyph generated only from pinned `textIcon "CC"` and color `#111827`. Verification: offline httptest fixtures pin chat-path Bearer auth, CLI-header isolation, model/token normalization for id and alias overrides, Messages-lane Anthropic header and tool shaping, Claude-to-OpenAI response translation, plus frontend registry/metadata/model/artwork assertions. No live provider, login or quota validation was performed.

# Naver CLOVA Studio native provider
Add the isolated `clova-studio` provider, alias `clova`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the native Chat Completions v3 endpoint `https://clovastudio.stream.ntruss.com/v3/chat-completions/<model>` with a Bearer Naver Cloud Platform key, not the OpenAI compatibility shim. OpenAI requests are translated into CLOVA messages, sampling fields, reasoning `thinking.effort`, output caps (`maxCompletionTokens` for HCX-007, `maxTokens` elsewhere), HCX-005 image parts and tool mode with its 1024-token floor; tool mode and thinking are mutually exclusive as upstream requires. CLOVA always streams upstream, so token, reasoning and tool frames are folded into OpenAI SSE chunks and accumulated into one completion for non-streaming clients, with the result snapshot emitted only when no tokens were streamed. Pin ships no artwork asset, so `web/public/providers/clova-studio.png` is a 128x128 glyph generated from pinned `textIcon "CS"` and `#03C75A`. Verification: offline payload/stream fixtures and frontend metadata, catalog and artwork assertions. No live provider, login or quota validation was performed.

# Cheaper Inference dual-surface provider
Add the isolated `cheaperinference` provider, alias `cinf`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: an OpenAI-compatible gateway whose 39-model catalog was captured live upstream (27 vision, all reasoning/tools, capabilities mirrored verbatim) and whose six GPT-5.x models are tagged `openai-responses` and routed to the stateless `/v1/responses` endpoint — `buildResponsesBody` hard-sets `store:false` on both conversion paths, satisfying the pinned store contract and overwriting any client `store:true`. The CI payload transport is ported whole: bodies ≥32KiB travel gzip-encoded, compressed wire bodies over 4MiB go through the same-origin chunked reservation protocol (manifest with sha256, 1MiB PUT parts, one `x-ci-payload-upload` inference dispatch with a `{}` body, best-effort DELETE cleanup that only fires when the dispatch fails — never delaying a successful stream), a 20MiB ceiling refuses oversized JSON with 413, and a returned upload URL is never followed — only the opaque uuid reservation id is used, shape-validated. The fail-closed media guard mirrors `ciTransportSupportsInput`: inline audio rides only gemini-3.7-flash on this catalog, no model has a verified pdf/video transport, and `normalizeCIMixedMedia` rewrites `input_audio`/`video_url` carriers into CI's MIME-typed file carrier only when two or more media kinds are present. The pin ships no artwork asset, so `web/public/providers/cheaperinference.png` is a 128x128 glyph from the pinned textIcon `CI` and `#31F889`. Verification: offline fixtures pin the responses/chat URL routing, `store:false` on the responses body, the three media refusals and the verified-audio pass, gzip tier round-trip, the full chunked reservation→parts→dispatch flow including the reservation-reference `{}` body, mixed-media normalization, reservation-id shape (URL-shaped ids refused) and the 20MiB 413, plus frontend metadata/catalog/glyph assertions. No live authenticated inference was performed.

# ChatPlayground native provider
Add the isolated `chatplayground` provider, alias `cpl`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the Clerk-authenticated web chat gateway on `/api/chat/azure|lmsys|perplexity`. The executor resolves the 33 pinned fallback models, accepts a direct Clerk JWT or a full `__client`/`__session` cookie export, mints and caches short-lived Clerk session JWTs with expiry, and builds the endpoint-specific payload with the required `botId` and `submissionId`. Streamed and non-streamed replies strip `CHAT_ID:` markers and become OpenAI SSE/completion frames; the 15,000-character per-message limit is enforced before dispatch. Pin ships no artwork asset, so `web/public/providers/chatplayground.png` is a 128x128 glyph generated from pinned `textIcon "CP"` and `#7C3AED`. Verification: offline fixtures pin model resolution, payload shape, bearer auth, CHAT_ID stripping and frontend 33-model/glyph assertions. No live provider, login or quota validation was performed.

# Charm Hyper gateway provider
Add the isolated `charm-hyper` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI passthrough over `hyper.charm.land/v1/chat/completions` with a passthrough catalog — the pinned snapshot lists `hyper/auto` and the live `/v1/models` endpoint (verified answering the public catalog on 2026-11-27) feeds refreshes. The pin carries the free-tier note (100 monthly Hypercredits on signup) in the auth hint. Artwork renders the pin-shipped `public/providers/charm-hyper.svg` mark to 128px. Verification: offline wiring fixtures pin metadata, config, catalog and executor registration, plus frontend metadata/model/artwork assertions. No live authenticated inference was performed.

# Cerebrium deployment native provider
Add the isolated `cerebrium` provider from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: a Bearer-authenticated OpenAI-compatible lane whose connection Base URL must be the deployment's own `/run` endpoint (`https://api.cerebrium.ai/v4/<project-id>/<app-name>/run`). A request without that URL is refused with 400 before any body is built or sent, so a configuration error never trips provider cooldown or circuit breaker; with a URL present the shared OpenAI forwarder handles chat, Responses and stream translation. The pinned static catalog contains one chat model, `meta-llama/Meta-Llama-3.1-8B-Instruct`. Pin ships no artwork asset, so `web/public/providers/cerebrium.png` is a 128x128 glyph generated only from pinned `textIcon "CB"` and `#EB3A6F`. Verification: offline httptest fixtures pin the missing-URL 400, exact deployment path, Bearer auth, body passthrough and reply, plus frontend registry/model/glyph assertions. No live provider, login or quota validation was performed.

# Adapta One web-chat native provider
Add the isolated `adapta-web` provider, alias `adp-web`, from OmniRoute pin `632d84f569f72893ed148e5b19dd05e2fff1a52a`: the Clerk-backed web chat lane on `/api/chat/stream/v1`. The stored `__client` cookie value is exchanged for an active Clerk session ID and short-lived JWT, cached until 30 seconds before expiry. OpenAI messages become Adapta `{role,parts}` with system text injected into the first user turn, and `text-delta` events (excluding the `quick-response` placeholder) are folded into OpenAI SSE/completion frames; public stream errors are redacted. All seven pinned models map to the pinned internal model id 14; native tool execution is not claimed. Pin ships no artwork asset, so `web/public/providers/adapta-web.png` is a 128x128 glyph from `textIcon "AW"` and `#6E3AD3`. Verification: offline Clerk-mint and stream fixtures plus frontend seven-model/glyph assertions. No live provider, login or quota validation was performed.

### Fixed
- Removed the shadowed `mimocode` provider row from the display registry, wire configuration, registry aliases and executor registration. `ResolveAlias("mimocode")` has always returned `mimo-free`, so that row could never be reached.
- Kept the compatibility aliases `mimocode` and `mimocode-free` pointing at `mimo-free`, and added `TestNoShadowedRegistryEntries` for registry ids that actually have wire configuration.

### Verification
- Red before the fix: the new test reported `mimocode` resolving to `mimo-free`. Green after removing the row.
- `TestMimocodeProviderCatalogAndAliases` updated to assert the canonical provider only; `go test ./internal/providers/ ./internal/proxy/executor/` pass; `tools/p1_gate.sh sec2-pb2` green.

### Fixed
- Collapsed the two equivalent Naga entries into `naga-ac`. Both rows shared the same endpoint, auth header, passthrough flag and models fetcher, so operators had to install one credential twice and health/usage split across two ids.
- Kept `naga-ai` as a compatibility alias to `naga-ac` in Go and in the web alias map, removed the duplicate registry/config/executor entries, and added `TestNagaAIAliasResolvesToNagaAC`.

### Verification
- `grep -rn '"naga-ai"' internal/providers` returns only the alias shim.
- `go test ./internal/providers/ ./internal/proxy/executor/` and `bun test src/lib` pass; `tools/p1_gate.sh sec2-pb1-rerun` green.

### Fixed
- Cursor is hidden with a TODO_OWNER note until its checksum/machineId wire executor exists. Posting to the bare `api2.cursor.sh` host could never serve chat, so leaving it visible made Check All mark all fourteen models dead.
- Removed `vertex` and `vertex-partner` from the registry, wire configuration, model catalogs, seeded free-tier list and web catalog. No Vertex executor is registered and no project/service-account provisioning exists for the generic lane, so advertising the entries was misleading; the stale comment claiming a shared Vertex executor was removed too.
- `huggingface` is unchanged: its registry kinds are `image` and `stt`, not chat, so the reported bare chat endpoint is not a live chat lane. The new test pins that it must not start advertising `llm` without a dispatcher.
- `gemini-cli` now declares `Format: "gemini-native"`, so fallback dispatches through the native handler that already probes a project id and calls `ForwardGemini` instead of POSTing to a bare `/v1internal` URL.

### Scope note
`TestM5DispatchLane` is scoped to the five ids named in the audit. A global "every llm provider has a lane" assertion also fails on unrelated web/cookie sessions, placeholder URLs and other pre-existing special lanes outside this task; those are not changed here.

### Verification
- Red before the fix: cursor not hidden, both Vertex ids present, gemini-cli format empty. Green after the dispositions above.
- `go test ./internal/providers/ ./internal/proxy/executor/ ./internal/handlers/chat/` and `bun test src/lib` pass.

### Fixed
- Removed the second copy of `gemini-2.5-pro`, `gemini-2.5-flash` and `gemini-2.5-flash-lite` from the Gemini catalog in both the Go registry and the web model list. The first entries stay; no model id disappears from the catalog.
- Added `TestProviderModelsNoDuplicateIDs` so a future port cannot reintroduce duplicate ids inside one provider.

### Verification
- Red before the fix: the new test named the three duplicated Gemini ids. Green after removing the second block in `registry_models.go` and `web/src/lib/models.ts`.
- `go test ./internal/providers/` and `bun test src/lib` pass; `tools/p1_gate.sh sec2-m3` green.

### Fixed
- Gemini 400 and thought-signature errors no longer write the full request body to fixed, world-readable `/tmp` files on every production rejection. Both dumps now require `9RX_DEBUG_DUMP=1`, use mode 0600, and keep request previews out of logs unless the same opt-in is set. Upstream error details are still logged.

### Verification
- `TestForwardGemini_DebugDumpRequiresOptIn` and `TestForwardGemini_DebugDumpWithOptIn` exercise a real 400 response with a thought-signature error and assert the two paths are absent or present accordingly.
- `tools/p1_gate.sh sec1-m2`: all steps green.

### Fixed
- JSON-schema guardrail policies can now be saved and enforced from the dashboard. `json_schema` is accepted as a detector name, schema patterns are validated as JSON Schema rather than compiled as regexes, and request-level `customPatterns` are merged into the config the resolver actually reads. A schema-only policy now enables the engine on its own.
- Inbound JSON bodies that violate the schema are refused with HTTP 400 naming the offending fields; buffered responses keep the existing block behaviour and streaming responses remain unblocked. `wiki/security.md` documents the supported shape and the coverage boundary.

### Verification
- `TestSchemaOnlyPolicyEnablesEngine`, `TestValidateJSONSchemaRejectsMalformedDocument`, `TestInboundJSONSchemaBlockNamesOffendingField`, the extended `validateGuardrailConfig` table, `TestHandleCreateGuardrailPolicy_MergesTopLevelSchemaPattern` and `TestHandleCreateGuardrailPolicy_RejectsMalformedSchema`.
- `go run ./tools/sitegen -out _site` regenerates `security.html` with the new text.
- `tools/p1_gate.sh sec1-m1`: all steps green.

### Fixed

- Bound `CompressContainerOutput` for small positive line budgets without panicking on short tables; preserve fitting output and existing large-budget behavior (issue #18).
- Replay unknown-length request bodies completely after the bounded TPM token scan, while retaining the original body closer and prefix-based charge (issue #14; duplicate #24).
- Close abandoned Qoder rewrite pipes and upstream reads on consumer return or cancellation, preserving normal completion and producer errors (issue #26).
- Retain all announced item identities and final snapshots in the Responses bridge's terminal output array (issue #16, terminal-only scope).
- Force termination and confirm exit of an unhealthy startup child before removing its matching PID claim; retain claims and cleanup errors when termination fails (issue #19).

### Verification

- Each fix passed `go build ./...`, `go vet ./...`, and `go test ./internal/... -count=1` serially with real exit codes.
- Each new guard was proven by a core mutation that failed, followed by restoration and passing tests.
- Daemon lifecycle guards executed on Windows/amd64 with isolated child processes and data directories; Linux/amd64 and Darwin/arm64 daemon tests cross-compiled but were not executed locally.
- No tracked frontend files changed; genuine baseline assets were built only for Go embed preparation. No live provider accounts or production databases were used.

### Scope notes

- The permitted `json_guard.go` number-precision path for issue #17 was already protected in the baseline. An unnecessary parser prototype was rejected and restored; no generic-decoder behavior was changed.
- The separate `sanitize.go` precision path, Responses non-terminal output-index collisions, and follow-up cases noted on issues #10/#15 remain outside this batch. These local fixes do not imply those issues are fully resolved.
- Issue replies and closure notes are owner-reviewed drafts only; no issue was posted to or closed by this batch.

### Fixed
- Provider-count claims in README and wiki now come from code instead of hand-maintained literals. `tools/sitegen/providercount` walks `providers.KnownProviders` through `ClassifyProvider` and prints `{"total":344,"apikey":265,"oauth":34,"freeTier":23,"free":11,"webCookie":11}`; the same tool's `-write` mode refreshes every generated span. `make readme-count` is the regeneration entry point.
- Replaced the stale 154/91/28/29/6 figures in README, the wiki home page, the providers page and the comparison page. The icon map follows the heading whose number is no longer baked into the slug.

### Verification
- `go run ./tools/sitegen/providercount` returns the JSON above; `grep -rn '"154' README.md wiki/` returns 0.
- `TestCollectMatchesRegistry`, `TestReplaceMarkers`, `TestReplaceMarkersRejectsUnknownField`, and the full `go test ./tools/sitegen/...` suite pass.
- `tools/p1_gate.sh sec1-h3`: all steps green. The `make` binary is not installed in the local environment, so the target command was verified directly with `go run ./tools/sitegen/providercount -write`.

### Fixed
- Dashboard mutations now write their audit entries through `RecordAuditChainEntry`, so each row carries the hash of its predecessor instead of an unchained insert. `EnsureAuditChainColumns` is a real idempotent migration (chain columns plus `idx_audit_prev_hash`) and runs at boot alongside the other additive columns.
- Added the admin-only `GET /api/audit/verify` endpoint. It walks the chain, reports the first tampered row, and ignores pre-migration entries with no hashes.

### Verification
- `TestEnsureAuditChainColumnsIsIdempotent`, `TestRecordAuditWritesChainedEntry`, `TestHandleVerifyAuditChain`, plus the existing intact and tamper-detection tests.
- `tools/p1_gate.sh sec1-h2`: all steps green.

### Fixed
- Dashboard login no longer issues a session from a correct password alone when TOTP enrollment is enabled. The previously dead `totpLoginGate` now runs on the login path: a missing code receives `200 {"totpRequired": true}` with no cookie, a wrong code receives a generic 401, and a valid TOTP or backup code passes. Backup codes still burn on use, and failed second factors count toward the same per-client lockout as password failures.
- Added the public `POST /api/auth/login/totp` step-up route plus a second-step code form in `LoginView.svelte`, so the operator finishes sign-in on the same screen. The API client now shares one login POST helper between both steps.

### Verification
- `TestHandleAuthLogin_TOTPDisabledUsesPasswordAlone`, `TestHandleAuthLogin_TOTPRequiredWithoutCodeIssuesNoSession`, `TestHandleAuthLoginTOTP_CorrectCodeIssuesSession`, `TestHandleAuthLoginTOTP_WrongCodeIsUnauthorized`, `TestHandleAuthLoginTOTP_BackupCodeBurnsOnUse`.
- `tools/p1_gate.sh sec1-h1`: go build, vet, full `go test ./... -count=1`, `bun test src scripts`, `bun run build`, svelte-check ratchet and post-web Go gates all green.

# Gitlawb MiMo lane chat route fix
Point the Gitlawb Opengateway MiMo lane at its real chat route, `/v1/xiaomi-mimo/chat/completions`. The registered BaseURL carried the bare lane prefix, and the gateway answers POSTs to that path with 404 `Not found. Use POST /v1/chat/completions.` — every MiMo chat request through the router failed before this fix. The suffixed route is verified live against the gateway: it returns 401 `Invalid API key` for an invalid key, i.e. it reaches authentication and serves the lane. No other lane config changes.

### Fixed

- `EnsureTrailingUserTurnBody` now recognizes a same-length replacement of an emptied trailing user turn, so the `Continue.` placeholder is preserved through the encoded Claude Messages body path (#10).
- Zed whole-body reads inspect one byte beyond the 10 MiB limit. Exact-cap responses pass; larger responses return a sanitized 502 instead of silently forwarding truncated output (#15).
- `sanitizeToolArgs` reuses `unmarshalNumbered`, preserving integer arguments above 2^53. Numbered Read `limit`/`offset` values are clamped before unsafe integer conversion (#17).

### Verification

- Each fix has a regression guard, an expected-red mutation check, and a restored green run.
- `go build ./...`, `go vet ./...`, `go test ./internal/... -count=1`, and `go test ./... -count=1` all passed locally with exit 0.
- No tracked frontend, dependency, provider registry, or CI files changed.

### Fixed
- Scoped the usage-chart keyboard tooltip locator to the chart's own container. The previous page-wide `getByRole('status')` also matched the update banner and failed in strict mode; the tooltip assertion itself is unchanged.
- Pinned the "Prompt Cache" trigger into view in the 200px viewport dropdown test. At that width the header collapses and the trigger cannot be clicked in its natural position; the assertion still measures the panel's bounding box, so the clamp regression remains covered.
- Seeded the chart cache tests on the UTC date of the final bucket while staying inside the local-midnight window. The old fixed `-1 hour`/`-1 minute` offsets crossed midnight on CI and landed in yesterday's bucket.

### Verification
- `bun test e2e/mobileDropdowns.test.ts e2e/usageChartA11y.test.ts`: 7 pass, 0 fail locally on `origin/main`.
- Full `bun run e2e` run locally before pushing.

### Fixed
- CodeBuddy CN connections now render their quota rows in the usage panel. `fetchProviderUsage` had a case for `codebuddy-intl` but none for `codebuddy-cn`, so every CN connection fell through to the default branch and answered `{"quotas":{}}`. The panel showed "Account active. No quota limits tracked." while the intl lane showed its Monthly / Bonus Pack rows.
- `fetchCodeBuddyIntlUsage` became `fetchCodeBuddyUsage(ctx, provider, ...)`: both deployments answer the same billing meter contract, so the envelope, the refill/bonus split and the row names are parsed once, and only the origin plus the client identity are selected by provider. The intl entry point is kept as a wrapper.
- The CN identity is read from `providers.KnownProviders["codebuddy-cn"].StaticHeaders` rather than hardcoded, so the billing read presents the same CLI build the chat lane sends. `X-Domain` is derived from the billing origin because the executor overrides the registry's `www.codebuddy.cn` per connection.
- Error messages in the intl path said "CodeBuddy CN …" regardless of the lane; they now name the provider that answered.

Verification: `go build ./...`, `go test ./internal/handlers/dashboard/` (7 new cases pinning dispatch, CN identity headers, unchanged intl identity, error naming, the empty-account read, the blank-token path and that the shared registry map is not mutated).

### Fixed
- `handleTestCompatibleModel` now captures `providerId` before awaiting and refuses to write latency, status or error when the panel has switched. The guard is present in both the success path and the catch path.

### Verification
- `bun run ratchet:svelte`: 63 errors, baseline 63. `bunx oxlint --deny-warnings`: 0 warnings.
- `tools/p1_gate.sh sec3-cb4`: all steps green.

### Fixed
- Both combo lanes now call one `routeComboModels` dispatcher. The messages/responses lane used to honour only `smart` and `tokenmaxxing`, so `cache-optimized`, `auto`, `quota-weighted`, `reset-aware` and `lkgp` silently behaved like stored order despite being offered in the UI.
- Added `TestRouteComboModelsParity` for all seven strategies, using fresh state per case and member-set comparison for clock-scored strategies.

### Verification
- `go test ./internal/handlers/chat/ -run TestRouteComboModelsParity -count=5` stable.
- `tools/p1_gate.sh sec3-cb1`: all steps green. A later full gate surfaced a clock-order flake in the new test; its tolerance was fixed in a follow-up `test(chat)` commit before this branch was finalized.

### Fixed
- A Check All sweep now ends with a terminal status for every id it started. Ids still `testing` after `Promise.allSettled` become `error`, the progress counter is set to the full total, and the summary is recomputed from the finalized statuses, so the total matches the visible rows.

### Verification
- `finalizeSweepStatuses` tests cover the stuck case and confirm statuses outside the sweep stay untouched; `formatCheckAllSummary` then reports total 3 for three visible rows.
- `bun test src/components/connections/modelCheckAll.test.ts`: 16 pass; `tools/p1_gate.sh sec3-ca6`: all steps green.

### Fixed
- Probe response parsing now unwraps one generic `{"data":{...}}` envelope after the existing Cline unwrap, when the object has exactly one object-valued field carrying `choices` or `content`. Multi-field objects and deeper nesting are left alone.

### Verification
- `TestParseProbeBody_UnwrapsSingleObjectEnvelope` was red before the fix and green after; `TestParseProbeBody_LeavesMultiFieldObjectAlone` pins the boundary.
- `tools/p1_gate.sh sec3-ca4-rerun`: all steps green.

### Fixed
- Model-test responses now carry `connectionId`, the account the resolver actually chose for the probe. A context-carried recorder is installed by `probeModel` and written by `getBestConnectionWithContext`, so no route header or client pin is needed and media lanes work too.
- The dashboard appends `(via <id>)` to failed verdicts, so an operator can tell a dead model from one account in cooldown. Added backend resolver and frontend parser tests.

### Verification
- `go test ./internal/handlers/chat/` with `TestProbeConnectionRecorderGetsResolvedConnection`, `bun test src/components/connections/modelCheckAll.test.ts`.
- `tools/p1_gate.sh sec3-ca2`: all steps green.

### Fixed
- "Disable dead models" now disables only verdicts that are hard `error`. A `blocked` verdict is an account cooldown that resolves on its own; disabling it used to remove the model from `/v1/models`, every picker and every combo permanently.
- The button tooltip now says cooldown models are left alone. Added `isDeadProbeStatus` with a regression test covering error, blocked, testing, ok and unprobed states.

### Verification
- `bun test src/components/connections/modelCheckAll.test.ts`: 13 pass.
- `tools/p1_gate.sh sec3-ca1`: all steps green.

### Added
- **AI/ML API provider (`aimlapi`, alias `aiml`).** An OpenAI-compatible aggregator at `https://api.aimlapi.com/v1/chat/completions`, Bearer key, routed through the shared OpenAI executor like Together and SumoPod. It shows up in the dashboard's API-key providers with a built-in list of eleven chat models (`openai/gpt-5.4-mini`, `anthropic/claude-sonnet-4.6`, `google/gemini-3.8-flash`, `deepseek/deepseek-v4-flash`, …). **Check Latest Models** reads `https://api.aimlapi.com/v1/models` and keeps only the `type: openai/chat-completions` rows, since the same catalogue also lists image, video, speech and Responses/Messages routes.

  The same key serves the **web search** and **web fetch** lanes through the AI/ML API Toolbox (`POST https://tools.aimlapi.com/v1/tools/run`): `/v1/search` with `model: aimlapi` runs `web/search` (`max_results` capped at the tool's limit of 20), `/v1/web/fetch` runs `litescrape/web-fetch` and returns the page as Markdown. Requests and answers are adapted in `internal/handlers/media/aimlapi_tools.go`, because the Toolbox takes `{"tool","input"}` on one endpoint rather than a vendor-shaped body.

  Key handling on the Toolbox lane: the key is attached only when the target is exactly `https://tools.aimlapi.com`, redirects are not followed, and the caller's own headers are not relayed upstream.

  Nothing changes for existing connections: no default, combo or fallback was touched.

### Verification

- `go test -count=1 -run Aimlapi ./internal/providers/ ./internal/handlers/media/`: registry entry, chat-row filter, request/response mapping for search and fetch, exact-host check, no redirect follow, no caller-header relay, upstream error text, `HandleSearch` dispatch.
- `cd web && bun test src/lib/providers.test.ts`: catalog wiring and artwork.

### Fixed

- CodeBuddy CN and International refresh now use the documented JSON `{}` POST with the single-use refresh token in `X-Refresh-Token`, site-specific `X-Domain`/User-Agent, `X-Auth-Refresh-Source: plugin`, and `X-Product: SaaS`. The International refresh URL now targets `www.codebuddy.ai`; successful device authorization persists `expiresIn` to `expiresAt`.
- OpenCode free inference retries overload responses up to eight total attempts with the pinned linear/capped backoff and jitter; cancellation stops the wait. `FreeUsageLimitError` still rotates once rather than entering the overload loop. If the freshly rotated stable session is also rejected, that exact session is expired so the next request mints a new one.

### Validation

- `go build ./...`
- `go vet ./...`
- `go test ./internal/... -count=1 -timeout=5m`
- Focused regression tests cover CN/International CodeBuddy headers and endpoint separation, error/refresh-token/expiry handling, device expiry persistence, overload success/eight-attempt cap/abort/backoff, preserved FreeTierError retry behavior, and second rejected stable-session expiry.

### Fixed

- Zed streaming JSONL path now closes the upstream response body after reading, so the connection is returned to the pool instead of leaking, and bodies over 10 MiB surface an error instead of being silently truncated.

### Validation

- `go vet ./internal/proxy/executor/`, `go build ./internal/proxy/executor/`

### Fixed

- Streaming requests for `gemini-*` models on the opencode-go route translate again: the executor's Gemini stream no longer drops every SSE event (its `data:` prefix gate and first-event skip predated the scanner that strips the prefix), so clients receive deltas, a finish reason, and stream termination instead of headers and silence.

### Validation

- `go vet ./internal/proxy/executor/`, `go test -count=1 ./internal/proxy/executor/`, including a new regression test streaming two SSE events through `geminiStream`.

### Fixed

- `POST /admin/health/reset` (all arms) now clears per-connection model locks for model names containing a dot — `gpt-3.5-turbo`, `gemini-2.5-pro`, … — by quoting the `json_set` path the same way the lock write does, and no longer writes junk nested keys into the connection data blob.

### Validation

- `go vet ./internal/db/`, `go test -count=1 ./internal/db/`, including new regression tests that lock a dotted model, reset per-model and provider-wide, and assert the blob keeps every `modelLock_*` key flat.

### Fixed

- A trailing user turn whose content the cleanup emptied is now replaced by the "Continue." placeholder instead of being shipped alongside it, so the fallback lane no longer answers 400 from Anthropic for a body the client never wrote that way.

### Validation

- `go vet ./internal/translator/`, targeted and full `go test -count=1 ./internal/translator/`, including a new regression test covering empty block array, blank string, and null content tails.

### Fixed

- Golden fixture comparisons (GCF block and PII mask sections) normalize CRLF line endings before comparing, so a Windows checkout made with `core.autocrlf=true` no longer fails `TestEncodeGoldenBlock` and `TestPIIMaskGolden` with a fixture-drift report that does not exist.

### Validation

- `go vet ./internal/compression/gcf/ ./internal/translator/`, `go test -count=1 ./internal/compression/gcf/ ./internal/translator/` on a Windows CRLF checkout (previously failing, now passing); fixtures unchanged so LF checkouts behave identically.

- Release sections carry the `v` prefix (`## [v1.0.0]`), matching what the
  release workflow's notes extraction and the dashboard changelog both expect;
  the pending-fragment splice now lands under this Unreleased heading instead
  of above the file title.

## [v1.5.64] - 2026-11-28

### Added
- **NoTrack Web, ChatPlayground, SYNTX.ai, Adapta One and Conol web-chat providers** — native executors ported from the pinned registry, with per-provider catalog metadata, artwork and frontend tests.
- **Eleven API-key providers** — UncloseAI (free anonymous gateway), FriendliAI, Databricks Model Serving, Snowflake Cortex, Charm Hyper, Token Kiosk, Token Market, TokenReply, Unifically, Gitlawb Opengateway (GMI Cloud) and Cheaper Inference. Cheaper Inference carries the 39-model catalog, the dual chat/Responses surface with a hard `store:false`, the CI payload transport (gzip tier, chunked reservation above 4MiB, 20MiB ceiling) and the fail-closed media guard.

### Fixed
- **Gitlawb MiMo lane chat route** — the config posted to the bare `/v1/xiaomi-mimo` prefix, which the gateway answers with 404 `Not found. Use POST /v1/chat/completions.`; the suffixed `/chat/completions` route is verified live and now registered.
- **Model lookup test flake** — catalog probe ids are percent-encoded, so display names containing spaces (baseten's "Kimi K2.7 Code") can no longer randomly break the synthesized request line.
- **golangci-lint debt** — 143 findings across the never-CI-linted provider batches resolved: unchecked closes, capitalized error strings, misformatted files, dead code, bodyclose and errorlint wrap-style fixes.

## [v1.5.63] - 2026-11-27

### Fixed
- **CodeBuddy token refresh** — CN and International use their site-specific JSON refresh API headers and endpoints; successful device authorization persists token expiry.
- **OpenCode Free overload handling** — retry overload responses with bounded backoff while preserving usage-limit rotation; retire a newly rotated stable session if upstream rejects it too.

## [v1.5.6] - 2026-11-21

### Added
- **OMP connect from an empty models.yml** — a fresh oh-my-pi install's empty (0-byte), whitespace-only, BOM-prefixed or comment-only `~/.omp/agent/models.yml` no longer fails connect with the raw `yaml: line 1: did not find expected <document start>` parser error: the patcher builds the whole nested `providers.9router` document from scratch (flow object value written verbatim, verified by re-decoding), and a file whose first content line is genuinely not a mapping is refused with an actionable message naming the file (issue #7).
- **Dual-cookie browser capture** — throwaway-browser and import-chrome results fill both dual-cookie fields for gemini-web and grok-web (the captured session used to be discarded on submit), the combined header keeps exact cookie names through Base64-padded values, and a missing timestamp/`sso-rw` cookie keeps the form open with a paste-it-manually note.
- **ZCode plan quota for pasted connections** — the quota tracker resolves the billing JWT from provider data (`zcodeJwtToken` → `zaiBusinessToken` → `accessToken` → `apiKey`) so legacy plan-JWT connections read their balance, and billing rejections (401/403, codes 3001/3012/401, `token_version`) answer with reconnect-via-OAuth guidance instead of a bare error.
- **Credential encryption guidance** — the OFF banner links "How to set it" straight to the README's Credential encryption section (32-byte padded-Base64 key, gateway-process env, persistence, `ROUTER_MASTER_KEY_PREVIOUS` rotation), and the command palette finds the section via `ROUTER_MASTER_KEY` (issue #8).
- **Confirmed `service take-over` migration** — shared port/process diagnostics, first-run alternative-port selection and actionable noninteractive conflict errors; legacy autostart is inspected read-only and disabled only on exact legacy gateway path matches, preserving unrelated Node apps and 9RouterX entries, with per-OS autostart discovery and migration documented.

### Fixed
- **Wiki navbar spacing** — the published wiki's top navigation regains flex spacing and 44px link targets after the homepage menu moved to `.site-nav`, without touching the mobile sheet behavior.
- **Space-safe daemon pidfiles** — executable paths containing spaces are preserved in daemon pidfiles.
- **Service autostart details** — the effective service port/data paths persist, supervised Windows launches stay out of the terminal picker, long scheduled-task commands import via UTF-16 XML, and cron/desktop global flags precede `start`.
- **Site icon sync** — the site renderer's icon annotations match the current README, with every current section pinned in a regression test so the Pages gate keeps holding.

## [v1.5.5] - 2026-11-20

### Added
- **Perplexity-web executor** — perplexity.ai's schematized SSE ask endpoint served by a browser session cookie: OpenAI-shaped streaming and buffered replies with reasoning_content for the pro-search narration, FNV-1a session continuation, and the reference-only tools hint.
- **Generic per-provider web-login** — one WebLoginConfig per provider (page, cookie domain, required token sources); POST /api/providers/{id}/browser-login and /import-chrome serve every configured provider and 404-name the rest. New configs: chatgpt-web and muse-web (Baidu Yiyan).
- **Persistent browser profiles** — per-provider profiles under <DATA_DIR>/browser-profiles/ (0700, locked per launch, wiped by POST /api/providers/{id}/reset-profile) keep re-logins warm; gemini-web deliberately stays throwaway.
- **Xvfb virtual display** — web-logins on displayless Linux hosts launch against an Xvfb display automatically for persistent-profile providers.

### Fixed
- **muse-web display identity** — the provider advertises Baidu Yiyan Web (Free) with the AuthHint naming Baidu Yiyan/ERNIE (historical-compatibility id), plus a brand guard walking every web-cookie provider.
- **UI hygiene sweep (audit Hallmark + MWG)** — svg-only provider artwork resolves as .svg (atmorouter broken image), emoji replaced with icons, autocomplete tokens on password inputs, explicit rel=noopener, instant focus ring, 100vw removal, dead manifest duplicate removed, AbortSignal.timeout, field-edge contrast token, cli-tools LCP priority, color-scheme meta, button nowrap, passive scroll listeners, toSorted conversions, named transition properties, service-worker waitUntil, decimal inputmode, sidebar/row/aria-labels, skip link, modal focus trap, toast aria-live, reduced-motion fallback, and view-level h1 headings.

## [v1.5.4] - 2026-11-19

### Added
- **Proxy pool harvest** — POST /api/proxy-pools/{id}/harvest ingests a batch of candidate proxies (up to 500), normalizes and deduplicates them, probes the new entries concurrently through the same dual-target probe the test button uses, and writes back only the survivors. Relay pools ingest without probing. The pool card grows a Harvest panel: paste, ingest & probe, one summary line.
- **Least-known-good provider strategy (lkgp)** — the combo ladder reorders by each member provider's ledger workload: the provider that has served the least in the last hour goes first, spreading traffic across the ladder. A failed read keeps the stored order; same-provider members keep their relative order.
- **Cache hit-rate telemetry** — GET /api/cache answers a hitRates block: the prompt-cache share of requests carrying cached tokens in the window, and the semantic cache's process-lifetime hit share.
- **Model arena** — POST /api/arena/run runs one prompt against up to six combo members side by side; the combos view grows the arena panel with member pills and a results grid (output, latency, tokens). API-key and compatible connections dispatch directly; OAuth and web-cookie members are reported as skipped with the reason.

## [v1.5.3] - 2026-11-19

### Added
- **PII vault with streaming detokenize** — `chat.pii_vault=on` replaces personal data in inbound requests with deterministic placeholders (`[PII:EMAIL_ADDRESS:ab12cd34]`) before the model or provider sees it, and restores the originals on the way back out — buffered answers and streamed frames alike, with a carry buffer for tokens the model emits across a frame boundary. Deterministic per value, so the conversation stays consistent; the mapping is memory-only and ages out.
- **Remote auto-backup** — each backup can leave the machine: a Telegram bot document upload or a GitHub contents-API write, best-effort, with the outcome on the same status row. The auto-backup scheduler also actually started at boot now — it existed but was never wired, so the schedule never fired.
- **Browser login for grok-web, perplexity-web and claude-web** — the throwaway-browser sign-in flow is parameterized into per-provider recipes (page, cookie domain, required cookie names) and three more providers run it. CDP reads HttpOnly cookies, so no DevTools needed.
- **Model-family grouping and cross-family flagging** — the family definition lives in one shared function; GET /api/combos derives `families` + `crossFamily`, create/update responses warn on a mixed ladder, and dispatch records each boundary crossing on the routing-explain panel. The boundary is the model line: gpt→gpt-mini is not a crossing, gpt→claude is.
- **Onboarding tour + doctor** — a first-run card with the three setup steps checked live, a health-check button, and a dismissal persisted in the settings blob; GET /api/doctor answers named, graded checks (database, login posture, connections, keys, backup destination) with fix hints.

## [v1.5.2] - 2026-11-19

### Added
- **Tool-loop watchdog** — `chat.tool_loop_watch` (off default | log | break) tracks tool-call signatures per session across requests; a response repeating the same call past `chat.tool_loop_threshold` (default 3) is logged and recorded on the explain panel, or withheld behind a clean 429 the agent can read. A break keeps the session record: a retry that changes nothing breaks again immediately, only a different call resets.
- **Combo spending ceiling** — a combo can carry `budgetLimitUsd` + `budgetPeriod` (daily | weekly | monthly | total), enforced once per dispatch before the member ladder is walked. Breach follows the budget breach mode: reject answers the generic 402; downgrade restricts the ladder to the cheapest priced member and flags it with `X-Budget-Downgraded`. The combo editor grows the field.
- **Fair-share admission** — under account-queue contention the freed slot goes to the client key that has been served the least (rolling in-memory ledger fed by the usage logger), with skip-credit aging so nobody starves past their timeout. Zero shares drain in the exact FIFO order the queue always ran.
- **Scoped dashboard access tokens** — mint `admin` | `write` | `read` bearer tokens (x-9r-access-token header) for scripting callers instead of sharing the dashboard session. Enforced per route and method, failing closed: an unknown, revoked or out-of-scope token never degrades to the anonymous path. Plaintext shown once at mint; stored under the engine-key hashing. Managed from the profile page.

### Fixed
- **Settings restart-loss** — the section normalizers (context guard, budget breach mode, session affinity, account TTLs, retry caps) applied their value live and then refused to persist it, so every one of those toggles silently reverted on the next restart. They now keep the section in the stored blob; only malformed payloads are stripped.
- **Shipped-but-404 dashboard routes** — thirteen routes existed only in the tests-only route table: the resilience panel and its reset, routing explain, the savings summary and burn rate (both shipped 404 in v1.5.1), settings history and rollback, plans apply-keys, tunnel repair, and the custom-model wildcard delete. All mounted on the real server now; the live smoke gate caught the first one and the route audit found the rest.
- **elevenlabs voices test** — the test stubbed the media package var while calling the chat handler, which reads the provider registry: it hit the real api.elevenlabs.io and only passed with network. It stubs the registry entry now.

## [v1.5.1] - 2026-11-18

### Added
- **Combo strategies exposed** — `cache-optimized`, `auto` (5-factor) and `reset-aware` now selectable from the dashboard combo dropdown; the backend supported them but the UI never offered the choice.
- **Audit log hash-chain** — every audit entry carries sha256(prevHash + canonical) binding it to the chain. GET /api/audit/verify walks the log and reports the first tampered row.
- **Burn-rate analytics** — GET /api/burn-rate returns the 24-hour sliding token and cost burn rate, with budget projections for keys with an armed daily cost limit.
- **gzip unwrap** — upstream responses that force `Content-Encoding: gzip` despite an identity request are transparently decoded before parsing.

## [v1.5.0] - 2026-11-18

### Added
- **Cross-provider session affinity** — `routing.session_affinity` (off default | combo | global) binds native client sessions (Claude Code, Codex) to the connection that served them through a persistent lease with the vendor's prompt-cache window TTL (Claude 5m, Gemini 60m, others 30m).
- **Connect command** — `9routerx connect <client>` patches the named AI client's config to point at this gateway. Dry-run shows the diff without writing; the real run backs up and writes atomically. A hooks-shaped payload is refused (CVE-2026-108593 guard). A dashboard Connect card drives the same patcher.
- **Savings Ledger** — one USD figure aggregating prompt-cache and compression savings for the window, with a per-source breakdown and top-5 list. Compression USD is computed per model from the pricing table at the input rate.
- **TOTP 2FA + backup codes** — the dashboard login can require a six-digit authenticator code (±90s skew) with ten bcrypt-hashed one-time backup codes. `9routerx reset-2fa` clears the enrollment after a dashboard-password confirmation.
- **Settings history + rollback** — every write snapshots changed keys (old/new/source) into a settingsHistory table capped at 100 per key. GET /api/settings/history and POST /api/settings/history/{id}/rollback. Credential keys are masked in both images and their rollback is refused.
- **JSON schema guardrail** — a custom pattern named json_schema validates buffered responses against a JSON Schema document; mismatches produce findings at the policy's action. Streaming responses skip schema validation.
- **Hermes adapter** — the tenth clientconfig adapter writes the gateway endpoint and credential into ~/.hermes/config.yaml.

### Fixed
- **muse-web provider registered** — the executor, alias and models were in place but the registry entry was missing, making the provider unreachable from every catalog surface.

## [v1.4.0] - 2026-11-17

### Added
- **Zero-retry dedup + attempt caps** — a body that just failed a transient status is remembered (LRU 512, TTL 5 menit); request berikutnya dengan body sama melewati retry ladder langsung ke fallback, dan cap attempt fallback kini bertingkat exact > provider > global lewat `retry.attempt_caps`. Semua default = perilaku lama.
- **Context window guard** — kandidat fallback yang window-nya tidak muat estimasi prompt (chars/4, tanpa tokenizer) di-skip dan rantai lanjut ke provider berikutnya; `fallback.context_guard` = skip (default) | truncate | off.
- **Budget downgrade** — `budget.breach_mode` = reject (default) | downgrade: breach tidak langsung 402 melainkan reroute ke model termurah yang lolos context guard, dengan header `X-Budget-Downgraded`; 402 generik hanya saat tidak ada kandidat.
- **Routing explain** — `GET /api/routing-explain?limit=N` (ring 200 entri in-memory) + panel dashboard menampilkan kandidat yang dipertimbangkan dan alasannya.
- **Health radar** — agregasi p50/p95/uptime 24 jam per provider (tabel freeProviderRadar), tie-breaker fallback gabungan health+latency di bawah urutan config, kolom p50/uptime di panel Free Provider Health.
- **Recovery notification** — provider yang keluar dari cooldown menghasilkan notifikasi recovery dengan dedupe key `<provider>#recovery`.
- **Account blacklist TTL** — `accounts.blacklist_ttl` (menit; 0 = perilaku lama) memarkir koneksi 401/403/402 dari rotasi sesuai TTL operator.
- **Web Cookie Providers section** — kategori lane cookie tampil sebagai seksi sendiri di halaman Providers; claude-web tetap terlihat dengan badge disabled saat gate-nya off.

### Changed
- **Auto-prune dead keys** — koneksi yang menjawab 401/403/402 ditandai `disabledReason` + timestamp (badge merah di daftar koneksi); sweep berkala melepasnya dari pool aktif setelah `keys.autoprune_ttl` (0 = sweep off).

## [v1.3.0] - 2026-11-17

### Added
- **Claude Web (unofficial, opt-in)** — provider `claude-web` untuk claude.ai lewat sessionKey browser. Nonaktif secara default: butuh `CLAUDE_WEB_ENABLED=true` atau toggle di bagian Web Cookie Providers. Melanggar ToS Anthropic dan bisa berhenti kapan saja; tidak ada jaminan dukungan.

### Changed
- **Dashboard dimuat per tab** — view besar (Endpoint, Token Saver, Jailbreak, Quota Tracker, Analytics, CLI Tools) sekarang di-lazy-load, jadi bundle awal tidak lagi membawa seluruh dashboard.

### Fixed
- **Tabel lebar di mobile** — tabel 540-850px kini scroll di dalam kartunya sendiri, kolom sekunder disembunyikan di layar kecil sehingga halaman tidak lagi melebar.
- **Polling saat tab tidak aktif** — semua timer view berhenti menghitung ketika tab browser disembunyikan.

## [v1.2.2] - 2026-11-15

### Fixed

- **Usage page froze on real data** — a 30-day window whose live data carried a real
  `other` model family inside the top six, plus smaller families below the cutoff,
  produced two chart series named `other` once the tail fold ran. The duplicate key
  crashed the chart render mid-update, which froze every reactive update on the page:
  the period picker and the section menu stopped responding until a hard reload, and
  the remembered period made it look permanently stuck on Last 30 days. Both the
  analytics trend chart and the overview usage chart now merge the tail total into the
  existing `other` entry instead of pushing a second one.

## [v1.2.1] - 2026-11-14

### Added

- **Three-way comparison docs** — a `9RouterX vs 9Router vs OmniRoute` section in the
  README (facts-first table with live-checked star counts, on-paper wording where no
  public benchmark exists) and a matching wiki page with the OmniRoute column.

### Fixed

- **Usage analytics batch** — the period picker no longer locks up while the 5-second
  usage polls run; request-details pagination uses one page size everywhere and resets
  on a period switch (a stale page no longer strands an empty list); the usage chart
  falls back to raw usage history when the daily rollup is empty (tokens, cost and the
  all-time window span), so the chart no longer draws zeros next to real data; buckets
  that carry totals without a model split render as a single series; the Est. Cost card
  renders a compact amount (`Rp 25,3 rb`, `$25.3K`) instead of truncating, with the full
  figure on hover.
- **Usage stats fallback** — day+ windows (7d/30d/60d/90d/all/custom Nd) recompute from
  raw history when the `usageDaily` rollup carries nothing, so the stats cards agree
  with the chart instead of reading zero. A populated rollup still wins; an empty
  window stays empty.
- **Test stability** — the elevenlabs voices test stubs its upstream URL instead of
  calling the real API; the CI test job runs with outbound network sealed
  (`ROUTERX_BLOCK_NET=1`), so an un-stubbed upstream fails with an explicit message;
  the bootfx integration test polls briefly for asynchronously written usage rows;
  real-upstream smoke tests get a `//go:build network` tag run weekly instead of on
  every push.

### Notes

- The Details tab reads `requestDetails` after the retention pruner has kept the newest
  5,000 rows, so very long windows report the retained total rather than everything the
  ledger ever wrote; `usageHistory` retention is separate.
- "Today" on the dashboard is the server's local calendar day (local midnight), not a
  UTC day — comparisons against a UTC-range SQL query will differ by the UTC offset.

## [v1.2.0] - 2026-11-13

### Added

- **Cache-aware sticky TTL** — combo routing gains a `ttl` mode where the same
  account stays pinned for a configurable window, matching vendor prompt-cache
  lifetimes so cached tokens are reused instead of re-billed.
- **Auto-prune dead connections** — connections accumulating consecutive
  permanent credential failures (401/403-banned/402) are deactivated from
  rotation automatically. Ships OFF with dry-run ON for observation.
- **Dual-column cookie input** — Gemini Web and Grok Web session cookies get
  separate primary/secondary fields with auto-split paste detection.
- **Burn-in protection** — accounts accumulating 429/5xx failures walk a
  suspect → heal (1-in-5 throttle) → rescue (out of rotation) cycle. Ships OFF.
- **Windowed-LRU** — `ROTATION_WINDOW=N` restricts round-robin selection to the
  top N candidates to prevent pool-wide burn-in. Default 0 (off).

### Fixed

- **Standalone homepage** — the landing page is pure design; the full README
  renders at `readme.html` instead of being embedded under the hero.
- **Footer polish** — brand row, link columns, legal line, and the wordmark
  finale with the dashboard's accent glow.
- **Responsive navbar** — sticky glass bar with a mobile hamburger menu that
  closes on Escape, link click, and resize.
- **Provider catalog** — grid of real registry names with per-auth breakdown.
- **Security** — dashboard management routes restricted to operator credentials;
  API keys stored hash-only (plaintext reveal legacy-only); locality guard
  ignores the Host header; updater archive extraction bounded; A2A fail-closed
  when enabled without a token.

## [v1.1.4] - 2026-11-09

### Security

- **Dashboard management is operator-only** — client engine keys can no longer
  create, rotate, delete or re-policy API keys, change settings or trigger
  updates; those routes answer `403` unless the caller holds a dashboard session
  or the local CLI token. Two read-only metadata endpoints
  (`/api/providers/catalog`, `/api/models/caps`) still accept an engine key.
- **API keys are stored hashed again** — create and rotate keep only an
  Argon2id verifier plus a SHA-256 lookup index; the secret is returned once and
  never written to the database. Rows from the plaintext era stay revealable
  until they are rotated, and spend accounting follows the row so quotas,
  budgets and the ledger prune keep working across a rotation.
- **Locality no longer trusts the Host header** — the default-password guard and
  provider-node exceptions classify callers by socket peer (and the trusted
  client-IP resolver for proxied logins), so a spoofed `Host: 127.0.0.1` gains
  nothing.
- **Updater is decompression-bomb-proof** — release archives are capped at 64
  entries / 256 MiB per entry / 512 MiB expanded, ZIP symlinks are refused, and
  the extracted bytes must parse as an executable for the running platform
  (ELF / Mach-O / PE) before anything replaces the binary.
- **Fail-closed defaults** — an enabled A2A server without a configured token
  refuses every request; the gateway binds `127.0.0.1` unless `HOST` says
  otherwise; key-reveal responses carry no-store headers and an audit line.
- **Plaintext storage is announced** — without `ROUTER_MASTER_KEY`, the boot
  log and the dashboard both say credential encryption is OFF.

### Changed

- **403 on operator-only routes** carries the explicit `forbidden` error code
  instead of the quota-shaped one the status mapping produced.
- **Budget cutoff wording** — README, wiki and the Plans dialog now say the
  ceiling is checked when a request starts (a request already in flight can
  overshoot slightly) instead of implying a continuous limit.

## [v1.1.3] - 2026-11-08

### Added

- **llms.txt** — the Pages site now publishes the LLM-crawler site map at
  `https://yanstd888.github.io/9routerx/llms.txt`: every documentation page,
  the registry facts (155 providers, 248 free models / 24 keyless) and the
  quick facts AI assistants need to drive the gateway.
- **JSON-LD structured data** — the homepage carries a schema.org
  SoftwareApplication block (name, platforms, description, download URL) so
  search engines render richer results for the project.

### Changed

- **npm package metadata** — the `9routerx` package description and keywords
  now describe what the gateway actually does (token saver, Claude Code /
  Cursor / Cline / Codex routing, keyless free models, MCP Server, A2A) instead
  of five generic words.

## [v1.1.2] - 2026-11-08

### Fixed

- **Releases-API fallback could replace the gateway with the tray binary** —
  caught by the v1.1.0→v1.1.1 release E2E. GitHub lists release assets
  alphabetically, so `9routerx-tray-windows-amd64.exe` sorts before
  `9routerx-windows-amd64.exe`, and the updater's asset matcher — which
  substring-matches OS and arch — returned the tray. The install then
  verified cleanly (the digest was the tray's own SHA256SUMS entry) and
  replaced `9routerx.exe` with the systray companion. The matcher now skips
  tray assets in both its scan and its non-checksum fallback, so the fallback
  can only ever select the main binary, wherever the tray asset sits in the
  list. The manifest path was never affected: `downloadUrls` names the main
  binary per platform explicitly. Windows installs still running v1.1.0 carry
  the old matcher in their own binary — update those manually (release page
  or `install.ps1`) rather than through their Releases-API fallback.

## [v1.1.1] - 2026-11-08

### Fixed

- **Tray companion name** — the Windows tray tooltip and menu header still
  rendered the old product name ("9Router Go (Stopped)", "9Router Go (Port
  20128)", …) on released v1.1.0 binaries. The state titles in `internal/tray`
  now say **9RouterX** in every state (Running / Stopped / Port conflict /
  Unknown); no user-visible "9Router Go" string remains in the tray tree.
- **Tray and executable icons** — the tray icon and the Windows executables
  still carried the old 9router-go artwork. `tools/icongen` (new) builds the
  multi-size `.ico` (16/24/32/48/64/128/256 px frames, 32-bit BGRA + AND
  mask) straight from the 9RouterX logo (`web/public/logo-9routerx.png`);
  `cmd/9routerx-tray/tray.ico` is regenerated (the go:embed'd runtime tray
  icon) and both `9routerx.exe` and `9routerx-tray.exe` now embed it as a
  Windows resource (`rsrc_windows_amd64.syso`, generated with go-winres and
  linked automatically by `go build`), so Explorer, the taskbar and the tray
  all show the new icon. Regenerate after a logo change with `make icons`.
- **Auto Update path** — `version.json` advertised 1.1.0 without a sha256,
  and since #72 a digest-less manifest is refused by design, so every install
  fell through to the GitHub Releases API — which returned HTTP 500 for some
  users, ending in "manifest error (manifest carries no sha256 for 1.1.0),
  github releases error (github releases HTTP 500)". The release workflow now
  publishes per-platform `sha256s` (plus per-platform `downloadUrls`) into
  `version.json` from SHA256SUMS.txt at release time, and `checkManifest`
  selects the digest for the running platform, so the manifest alone carries
  everything an install needs and the release-API fallback is no longer on
  the critical path.

## [v1.1.0] - 2026-11-08

### Added

- **Interactive CLI menu** — bare `9routerx` on a real terminal now shows an
  arrow-key picker (Bubble Tea + lipgloss, MIT; highlight uses the dashboard
  accent `#2f5bd3`): ↑/↓ or j/k navigate, Enter selects, q/Esc/Ctrl+C quit.
  Number keys `1`-`6` with `0` exit keep the old direct-select behaviour and
  Enter still defaults to item 1 (open dashboard). Pipe/CI/service stdin
  automatically falls back to the plain numbered menu, exactly as before, and
  the default port line in the header is `http://127.0.0.1:20128`.

### Changed

- BREAKING-ish: default port 888 → 20128 for ecosystem compatibility with
  9router / 9router-go; set `PORT=888` to keep the old behavior.
- docs: npm install as primary install path; npm badges
- docs: acknowledgments table with live star badges; attribution fixes (headroom source, frontend deps)
- CLI output is emoji-free: the update notice prints as
  `[UPDATE] v<x.y.z> available — run '9routerx update'`, success lines print
  `[OK]`, warnings print `[WARN]`.
- Errors from menu actions (start against a busy port, failed stop) render
  inside the interactive picker instead of being lost on the redrawn screen.
- Binaries grow ~1 MB from the TUI dependency (windows-amd64 `-ldflags "-s -w"`:
  49.98 MB → 51.04 MB).

## [v1.0.0] - 2026-11-06

Forked from 9router-go (luqman-v1), upstream decolua/9router — attribution and thanks.

### Added

- **Per-key governance** — daily cost limit, request limit, IP whitelist, per-key system prompt, endpoint permissions, and policy templates applied across multiple keys (serenhope columns).
- **Token saver suite** — RTK input compression plus anti-slop injector, context squeezer, tool-call fallback, JSON guard, and Responses compact verification.
- **Output styles** — Caveman and Ponytail directive modes for compressed output.
- **Security event log** — per-event security log with alerting, TLS stealth hardening, and audit log v2.
- **Notifications** — notification feed, Telegram release notifications, and multi-target webhooks.
- **i18n** — Indonesian/English dashboard localization.
- **Free-tier catalog** — free-tier provider catalog entries with usage/cost tracking, plus custom credits tracking.
- **Routing strategies** — cache-optimized, auto, quota-weighted, and reset-aware combo routing strategies.
- **3-tier circuit breaker** — strike-breaker quota handling across subscription, cheap, and free tiers.
- **GCF compression** — pre-compressed `.br`/`.gz` dashboard asset serving.
- **Teams billing** — multi-seat/team billing support.
- **MCP server and A2A** — MCP (Model Context Protocol) server endpoint and agent-to-agent endpoints.
- **Config bundle** — import/export of configuration bundles.
- **Web executors** — ChatGPT web executor and browser-based provider executors.
- **Dashboard phase 4** — API key metrics, search/filter, bulk create, success rate and loop detection.
- **9RouterX rebranding** — full rebrand across README, wiki, skills, and docs; binary `9routerx` (`9routerx-tray` for the tray companion); module path `9routerx/proxy`; repository `github.com/yanstd888/9routerx`; wiki `yanstd888.github.io/9routerx`.

### Changed

- **BREAKING**: environment variables are renamed from `NINEROUTER_*` / `9ROUTER_*` to the `9ROUTERX_*` prefix (e.g. `9ROUTERX_URL`, `9ROUTERX_KEY`). Migration: rename the variables in your `.env`, shell profile, and deployment manifests; legacy spellings are still accepted for one release via the `internal/envcompat` fallback with a deprecation warning, and are dropped afterwards.
- **BREAKING**: product name `9router-go` becomes **9RouterX** — repository links now point at `github.com/yanstd888/9routerx`, the binary and CLI commands are `9routerx`, the module path is `9routerx/proxy`, and installers are fetched from `raw.githubusercontent.com/yanstd888/9routerx`.
- **BREAKING**: default gateway port `20130` → `888`. Migration: set `PORT=20130` in your `.env` to keep the old port.

[1.1.0]: https://github.com/yanstd888/9routerx/releases/tag/v1.1.0
[1.0.0]: https://github.com/yanstd888/9routerx/releases/tag/v1.0.0
