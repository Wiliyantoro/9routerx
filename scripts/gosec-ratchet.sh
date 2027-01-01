#!/usr/bin/env bash
# gosec ratchet gate — fails when the number of gosec findings grows above
# .gosec-baseline. The baseline is the count measured on the CI (linux) tree:
#
#   go install github.com/securego/gosec/v2/cmd/gosec@v2.31.0
#   gosec -fmt json -out /tmp/gosec.json ./...
#   python3 -c 'import json;print(len(json.load(open("/tmp/gosec.json")).get("Issues") or []))'
#
# Lower .gosec-baseline in the same PR when a fix drops the count. Running
# gosec on Windows reports a few extra windows-only findings, so a local
# Windows run needs GOSEC_REPORT pointing at a `GOOS=linux` report.
#
# GOSEC_REPORT=<path to an existing gosec JSON report> skips the scan and
# judges that report instead (used by the local simulation tests).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
baseline_file="$root/.gosec-baseline"
if [ ! -f "$baseline_file" ]; then
  echo "::error::missing $baseline_file — write the current gosec issue count there" >&2
  exit 1
fi
baseline="$(awk 'NF && $1 !~ /^#/ { print $1; exit }' "$baseline_file")"
if ! [[ "$baseline" =~ ^[0-9]+$ ]]; then
  echo "::error::.gosec-baseline must start with one integer, got: '$baseline'" >&2
  exit 1
fi

cleanup=""
if [ -n "${GOSEC_REPORT:-}" ]; then
  report="$GOSEC_REPORT"
else
  report="$(mktemp)"
  cleanup="$report"
  trap 'rm -f "$cleanup"' EXIT
  # gosec exits 1 whenever it reports findings; the JSON report is the source
  # of truth, so the exit code is only a failure when no report was written.
  ( cd "$root" && gosec -fmt json -out "$report" ./... >/dev/null 2>&1 ) || true
fi

if [ ! -s "$report" ]; then
  echo "::error::gosec produced no JSON report — is gosec installed? (go install github.com/securego/gosec/v2/cmd/gosec@v2.31.0)" >&2
  exit 1
fi

count="$(python3 - "$report" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as fh:
    data = json.load(fh)
issues = data.get("Issues") or data.get("issues") or []
print(len(issues))
PY
)"

echo "gosec issues: $count (baseline $baseline)"
if [ "$count" -gt "$baseline" ]; then
  echo "::error::gosec findings grew: $count > baseline $baseline" >&2
  exit 1
fi
if [ "$count" -lt "$baseline" ]; then
  echo "gosec findings dropped: $count < baseline $baseline — lower .gosec-baseline to $count in this PR"
fi
exit 0
