# Defect ledger

No verified application defects are open. See the [verification history](tasks.md#verification-history) for the fixture and live service results. Docker reported port 19090 occupied, so Prometheus tests used loopback port 19190. The Windows sandbox returned an invalid handle on a temporary file rename. The same object test and all six persisted crawls passed in native Windows with the atomic rename intact.

## Triage

- S0 · Unsafe outbound request, data loss or secret exposure. Disable the affected path and resolve before proceeding.
- S1 · Broken core flow, lost work or cap overshoot. Block the affected phase.
- S2 · Recoverable error or inaccurate secondary view. Track a regression test and target phase.
- S3 · Cosmetic or documentation issue.

Use open → reproduced → fixing → verified → closed. Reopen with fresh evidence if the symptom returns. Keep guesses separate from observations.

## Active defects

| ID | Severity | State | Task | Symptom | Next check |
|---|---|---|---|---|---|

## Closed defects

### BUG-003 · Anchor samples could exceed their byte limit

2027-01-02 · P01.2 · S2 · Closed. An 80-character label of three-byte UTF-8 characters produced 162 bytes because the parser stopped at the next character boundary after byte 160. It now backs up to the last complete character within the limit. `go test -run TestLimits ./internal/parser` is covered by the passing parser suite. The test expects 53 characters (159 bytes) in the sample and all 80 in visible text.

### BUG-002 · Fragment-only references dropped an empty query

2027-01-02 · P01.2 · S2 · Closed. Resolving `#section` against `https://x.test/a?` returned `https://x.test/a`. The standard resolver inherited the query string but lost the explicit empty-query flag. The [resolver](../internal/urlkey/urlkey.go) now preserves that flag for empty and fragment-only links. TestResolve failed before the change and passed with the original URL and hash after the fix.

### BUG-001 · Windows credential files inherited access for other users

2026-12-30 · P00.2 · S0 · Closed. After setup on Windows, `Get-Acl secrets/control_token` showed inherited Modify access for the local Users group. Unix mode bits did not replace the inherited Windows permissions. No credential values were committed or found in the inspected Compose logs. Prior local access cannot be ruled out.

The [Windows setup](../internal/local/private_windows.go) now restricts the directory before writing and protects each credential file. The account running setup, SYSTEM and Administrators retain access. `go test -run TestWindowsCredentialsPrivate ./internal/local` reproduced the failure before the fix. The [regression test](../internal/local/secret_windows_test.go) passed after the fix. Rerunning setup repaired all six files on this checkout and the live API and database checks passed again.

## Copy for each new issue

### BUG-NNN · Short symptom

- First seen, environment, revision and task
- Reproduction steps, fixture seed and settings
- Expected behavior and observed behavior
- Sanitized evidence and affected scope
- Hypothesis, confidence and a check that could disprove it
- Root cause, fix and changed paths
- Regression test, command, actual result and verification date
- Remaining risk and closure decision
