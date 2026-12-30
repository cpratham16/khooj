# Interface design · Khooj

## Layout

Use a light working surface with a dark ink navigation rail. Keep the active job name, mode, state and principal action visible. Navigation order is Search, Crawls, Graph, Site report, PageRank, Benchmarks. Put traces and service health under Diagnostics. Hide unavailable features with a short reason or disable the action with an explanation.

| Token | Value | Use |
|---|---|---|
| canvas / panel | #F5F7FA / #FFFFFF | Background and content |
| ink / secondary | #14263B / #475569 | Headings, text and labels |
| line | #CBD5E1 | Dividers |
| action | #1D4ED8 | Primary button, links and focus |
| success / warning | #166534 / #92400E | Indexed and retrying |
| danger / recorded | #B91C1C / #6D28D9 | Failure and playback |

Use system sans-serif with Segoe UI on Windows. Use a system monospace face for URLs, IDs and measurements. Use 28/36 px for page titles, 20/28 for sections, 16/24 for body and 14/20 for secondary data. Use tabular numbers. Space on a 4 px grid with 8, 12, 16, 24 and 32 px steps. Panel radius 10 px. Buttons and touch targets at least 44 px high.

## Views and interactions

The dashboard status strip announces initial checks, readiness, unavailable dependencies and an offline API. When liveness succeeds but readiness is missing or malformed, show unknown service status. Diagnostics lists each required check with a text label and icon. Refresh automatically ten seconds after a check finishes or manually with Check connection.

1. **New crawl.** Show Live web and Offline fixture as distinct options. Put full URL examples above a multiline field. Show valid seed and distinct host totals, per-line errors, scope and page presets before advanced controls. On Open web display “Links can lead to other websites.” Require focus terms only for focused mode.
2. **Run.** Headline “40 of 100 URLs admitted”. Below it show unique documents, indexed per engine, skipped, failed and throughput. Do not imply 100% indexed when the crawler drains. Keep Pause and Cancel separate. Confirm cancellation and explain retained results.
3. **Graph.** Start with at most 200 visible nodes. Aggregate larger sets by host, disclose sampled counts and allow expansion. Use a diamond for a seed, dotted outline for queued, spinner for fetching, check for indexed, triangle for retry and cross for failure. Provide the same data in a keyboard-accessible table. In the drawer show parent, status, duration, hash group and indexing state.
4. **Search.** Center a labeled search field above a compact results list. Show engine, result count and timing. Use a title link, readable hostname and two or three excerpt lines. Highlight matches using escaped text spans. Display the difference between an empty corpus, no matches and an unavailable engine.
5. **Replay.** Persistent purple Recorded badge, elapsed time, speed, seek and restart. Hide live job controls. Show Offline fixture for actual local crawling and Live web for external crawling.
6. **Analysis.** Show numerator and denominator for each issue. A clicked issue opens affected URLs. PageRank controls display iteration, damping, residual and a textual score table. Keep the full graph computation separate from the sampled visualization.

## Review checks

At 1440 px use a rail, graph and details pane. At 390 px collapse navigation and move details to a sheet. Keep wide tables in labeled scroll regions. Test keyboard focus, visible error text, 200% zoom, reduced motion and contrast of at least 4.5:1 for normal text. Batch live updates instead of announcing every event. Verify loading, empty, partial, paused, throttled, offline, failed and complete states with fixtures.
