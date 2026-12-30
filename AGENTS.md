# Khooj project rules

Read docs/memory.md, docs/tasks.md and docs/architecture-essentials.md before changing code. Check the working tree. Use the active task ID to locate the exit check in docs/implementation-plan.md. Read the relevant sections of docs/prd.md, docs/architecture.md, docs/DATABASE_SCHEMA.md, docs/api.md and docs/design.md when changing behavior.

- Work on one testable task at a time. Preserve existing user edits. Explain material changes to scope or dependencies. Record an unresolved conflict in docs/bugs.md.
- Exercise every implemented API route. Assert expected status, headers, response data and relevant side effects. Include authorization failures, invalid inputs and applicable security regressions. Record the actual output, skipped checks and remaining limits without disclosing credentials.
- Go entry points live in cmd/, domain code in internal/, SQL in migrations/, React TypeScript in ui/src/features/. PostgreSQL owns durable state. Redis coordinates hosts. Kafka carries document references. Go BM25 and OpenSearch return ranked links.
- Once scaffolded, run the relevant root commands: `go test ./...`, `go vet ./...`, `go test -race ./...` for concurrency, `npm --prefix ui run test`, `npm --prefix ui run build`, `docker compose config --quiet`. Format changed Go files with gofmt. Report missing prerequisites honestly.
- Never run load tests on public sites, disable crawl policy, expose control ports publicly, commit secrets or crawl data, delete persistent volumes, or activate paid infrastructure. Keep fixture routing separate.
- Never introduce RAG, a chatbot or a required topic filter. Do not mark a task complete without evidence. When contracts change, update migrations, handlers, fixtures, types and documentation together.
- Finish by updating docs/tasks.md, docs/memory.md and any affected docs/bugs.md entries. State what passed, what did not run and the next task ID.
