# Changelog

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
