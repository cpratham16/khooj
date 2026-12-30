# Defect ledger

No verified application defects have been recorded. Application behavior has not yet been tested. Planned failure drills belong in benchmarks.md until an observation contradicts an expectation.

## Triage

- S0 · Unsafe outbound request, data loss or secret exposure. Disable the affected path and resolve before proceeding.
- S1 · Broken core flow, lost work or cap overshoot. Block the affected phase.
- S2 · Recoverable error or inaccurate secondary view. Track a regression test and target phase.
- S3 · Cosmetic or documentation issue.

Use open → reproduced → fixing → verified → closed. Reopen with fresh evidence if the symptom returns. Keep guesses separate from observations.

## Active defects

| ID | Severity | State | Task | Symptom | Next check |
|---|---|---|---|---|---|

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
