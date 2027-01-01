# edgar-store

@../edgar-docs/project-context.md

## Commands
- Check before a PR: `go build ./... && go vet ./... && go test ./... -v`
- Regenerate types from `edgar-schemas`: `make generate`
- Regenerate Go from SQL: `sqlc generate`
- New migration: `migrate create -ext sql -dir migrations -seq <name>`

## Database
- Use `pgx` with `sqlc`. Queries are SQL files in `queries/`. Don't edit the Go
  that `sqlc` generates.
- Migrations use `golang-migrate` and live in `migrations/`. Never edit one
  that has been merged. Add a new one.
- Shares and prices are `numeric`, never a float type. Return them as JSON
  strings.
- Test queries against a real Postgres, not a mock.

## This repo
- Saving a filing replaces its rows and marks it `stored` in one transaction,
  keyed on `accession_number` (ADR-0003, ADR-0010).
- Raw XML has its own table. Don't read it in normal queries (ADR-0005).
- The read endpoints return only `stored` filings, and never raw XML
  (ADR-0012).
- Read responses are a public contract, described by the OpenAPI file in this
  repo. Don't rename or remove a field without asking me (ADR-0011).
- `GET /healthz` must exist, because `edgar-api` calls it for `/readyz`.
- Relevant ADRs: 0003, 0004, 0005, 0007, 0010, 0011, 0012.
