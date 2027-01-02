# edgar-store

Go service in Edgar Pipeline that owns the Postgres database. It will save
parsed filings from `edgar-parser`, track the status of each filing for
`edgar-fetcher`, and serve the filing data that `edgar-api` returns to clients.

So far it only has a health check. It doesn't connect to Postgres yet.

## Endpoints

| Endpoint | Returns |
|---|---|
| `GET /healthz` | 200 if the process is up |

Any other path returns 404, with the reason in `detail`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `LISTEN_ADDRESS` | `:8000` | Address to listen on |

## Run locally

Requires the Go version in `go.mod`, or newer.

```bash
LISTEN_ADDRESS=:8001 go run .
```

In another terminal:

```bash
curl localhost:8001/healthz
```

## Test

```bash
go build ./... && go vet ./... && go test ./... -v
```
