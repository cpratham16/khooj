# Khooj · project guide

See the [root README](../README.md) to run the project. The [tracker](tasks.md) distinguishes verified features from the planned design.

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

## Coding sessions

> Resume the current task in docs/tasks.md. Compare the handoff with the working tree. Reproduce any blocking bug first. Finish the next independently testable change, run its exit check and update the tracker, bugs and handoff. Do not claim unrun tests.

## References used for organization

- [Claude Code best practices](https://code.claude.com/docs/en/best-practices) informed the concise startup instructions and explicit verification checks.
- [Claude Code project memory](https://code.claude.com/docs/en/memory) describes project instructions and file imports.
- [Bilal Ahmad’s setup guide](https://bilalahmad72.com/blog/vibe-coding-setup-files/) informed the separation of product, architecture, quick reference and shared agent guidance.

The design choices and thresholds here are project proposals. Validate them locally before describing achieved results.
