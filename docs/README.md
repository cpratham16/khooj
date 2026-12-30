# Khooj · project guide

Unzip the archive at the project root, keeping the three agent files beside this folder. If the repository already has agent instructions, merge the new guidance into them and preserve existing rules. Keep the uppercase filename CLAUDE.md. This kit contains planning documents only.

## Read by task

| File | What it owns |
|---|---|
| [Implementation plan](implementation-plan.md) | Milestones, task details and acceptance tests |
| [Tasks](tasks.md) | Checkbox status and evidence |
| [Memory](memory.md) | Last handoff, decisions and next action |
| [Bugs](bugs.md) | Reproduction, hypotheses and verified fixes |
| [Product](prd.md) | User journeys, features and exclusions |
| [Essentials](architecture-essentials.md) | Short technical orientation |
| [Architecture](architecture.md) | Components, dependencies and failure handling |
| [Database](DATABASE_SCHEMA.md) | Tables, ownership, identity and migrations |
| [API and events](api.md) | Requests, responses and compatibility |
| [Design](design.md) | Visual system, interaction and accessibility |
| [Benchmarks](benchmarks.md) | Repeatable test runs and result template |
| [Shared rules](../AGENTS.md) | One source for [Claude](../CLAUDE.md) and [Gemini](../GEMINI.md) |

## First coding session

> Read the project rules, handoff and P00.1. Inspect the repository and existing manifests. Implement P00.1 only. Verify its exit check. Record the actual commands and results in the tracker, then leave the next task and any blocker in the handoff.

## Later sessions

> Resume the current task in docs/tasks.md. Compare the handoff with the working tree. Reproduce any blocking bug first. Finish the next independently testable change, run its exit check and update the tracker, bugs and handoff. Do not claim unrun tests.

## References used for organization

- [Claude Code best practices](https://code.claude.com/docs/en/best-practices) informed the concise startup instructions and explicit verification checks.
- [Claude Code project memory](https://code.claude.com/docs/en/memory) describes project instructions and file imports.
- [Bilal Ahmad’s setup guide](https://bilalahmad72.com/blog/vibe-coding-setup-files/) informed the separation of product, architecture, quick reference and shared agent guidance.

The design choices and thresholds here are project proposals. Validate them locally before describing achieved results.
