# Pentest-Swarm Read API (`internal/httpapi`)

A **read-only** HTTP API over the campaign store (`internal/store`). It serves
campaigns, their reports and findings, the weakness lifecycle, and the swarm
decision log that some other process has persisted. It **never** triggers scans,
writes to the store, or touches the swarm/LLM engine.

- Handler: `httpapi.NewHandler(store.CampaignStore) http.Handler`
- Mounted (with request logging, optional CORS): `httpapi.Mount(store, logger, httpapi.WithCORS(origins...))`
- Standalone server: `cmd/apiserver` (see [Running](#running))

All responses are JSON (`application/json`) unless noted (`.csv` endpoints return
`text/csv`). Errors use a consistent envelope:

```json
{ "error": "not found" }
```

Status codes: `200` OK, `400` on a malformed UUID or query parameter, `404` when
a campaign/report does not exist, `500` on an unexpected store error.

## Endpoints

All routes are prefixed with `/api/v1`. `{id}` is a campaign UUID.

| Method & path | Query params | Response |
| --- | --- | --- |
| `GET /health` | — | `{"status":"ok"}` liveness probe |
| `GET /version` | — | Build info: `go_version`, and `module`/`version`/`revision`/`build_time` when embedded |
| `GET /campaigns` | `limit` (int, ≤0 = all) | `{"campaigns":[CampaignSummary],"count":n}`, most-recent-first |
| `GET /campaigns/{id}` | — | `{"campaign":Campaign,"summary":{"finding_count":n}}`; `404` if unknown |
| `GET /campaigns/{id}/report` | — | The full `PentestReport`; `404` if no report stored |
| `GET /campaigns/{id}/findings` | `min_severity`, `verified` (bool), `cwe`, `owasp`, `host`, `q`, `page`, `size` | A `FindingsPage` `{items,page,size,total,pages}` (search then filter+severity-sort+paginate) |
| `GET /campaigns/{id}/findings.csv` | — | Findings as CSV (`text/csv`, attachment) |
| `GET /campaigns/{id}/weaknesses` | — | `{"weaknesses":[Weakness],"count":n}` lifecycle (open/closed, first/last seen), most-recently-seen first |
| `GET /campaigns/{id}/stats` | — | `{"summary":FindingsSummary,"stats_line":"..."}`; `404` if no report |
| `GET /campaigns/{id}/grouped` | `by` = `owasp` (default) or `host` | `{"by":...,"groups":{key:[finding]},"group_counts":{key:n}}` |
| `GET /campaigns/{id}/decisions` | `limit` (int), `agent` (exact, case-insensitive) | `{"decisions":[Decision],"count":n}` most-recent-first |
| `GET /campaigns/{id}/decisions/summary` | — | `{"total","by_agent":{agent:n},"total_tokens"}` explainability rollup |
| `GET /campaigns/{id}/decisions.csv` | — | Decision log as CSV (`text/csv`, attachment) |

### Parameter notes

- `min_severity` — one of `critical`, `high`, `medium`, `low`, `informational`;
  acts as a floor (findings at or above that severity).
- `verified` — `true`/`false`/`1`/`0`; a malformed value is `400`.
- `cwe` — any spelling (`CWE-89`, `89`, `cwe 89`); normalized before matching.
- `owasp` — substring of the category label (e.g. `A03`).
- `host` — an affected host (e.g. `api.example.com`).
- `q` — full-text search over title, description and affected components.
- `page` / `size` — 1-based page and page size (default size 50); out-of-range
  pages return an empty `items` list with correct `total`/`pages`.

An unknown campaign on the `weaknesses` and `decisions` endpoints returns an
empty `200` (there is simply no data), whereas `report`/`stats` return `404`
when no report has been stored.

## Running

```sh
go run ./cmd/apiserver --addr :8080 --db ./pentestswarm.db
# or build it
go build -o apiserver ./cmd/apiserver && ./apiserver --db ./pentestswarm.db
```

Flags / environment (flag overrides env):

| Flag | Env | Default | Meaning |
| --- | --- | --- | --- |
| `--addr` | `PORT` (as `:$PORT`) | `:8080` | Listen address |
| `--db` | `PENTEST_DB` | `pentestswarm.db` | SQLite store path |
| `--cors` | `PENTEST_CORS` | *(off)* | Comma-separated allowed origins; `*` for any |

The server opens the store read-only in practice (it only issues reads), logs one
line per request, and shuts down gracefully on `SIGINT`/`SIGTERM`.

Example:

```sh
curl -s localhost:8080/api/v1/health
curl -s 'localhost:8080/api/v1/campaigns?limit=10'
curl -s 'localhost:8080/api/v1/campaigns/<id>/findings?min_severity=high&verified=true&page=1&size=20'
```

For a browser UI on another origin, enable CORS:

```sh
./apiserver --db ./pentestswarm.db --cors https://ui.example.com
```
