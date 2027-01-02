# Defect ledger

No verified application defects are open after the [P01.1 checks](tasks.md#verification-history). Both fixture presets recovered with identical responses after restart. The live stack tests used a temporary Prometheus port because another project occupied 19090.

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
