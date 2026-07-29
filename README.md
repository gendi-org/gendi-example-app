# gendi-example-app

A realistic HTTP task-tracker service wired end-to-end by
[gendi](https://github.com/gendi-org/gendi). It is the flagship demo: one real
service, not a gallery of snippets.

## Run

```bash
docker run -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=tasks -p 5432:5432 -d postgres:18-alpine
cp .env.example .env
make generate && make run
```

## gendi feature map

| gendi feature | Where in this repo |
|---|---|
| services + `@service` deps | every slice; `internal/task/gendi.yaml` (`@user.service`, `@tag.service`) |
| parameters + contextual types | `internal/bootstrap/gendi.yaml`, `internal/httpx/gendi.yaml` |
| ProviderComposite + StructTag + Map (3 layers) | `cmd/api/main.go`; `test/integration/handler/suite_test.go` |
| tagged injection + element_type + `!tagged:` | `internal/httpx/gendi.yaml` (`http.controller`) |
| decorators + `@.inner` + decoration_priority | `internal/httpx/gendi.yaml` (version_header, logged) |
| method constructor | `internal/httpx/gendi.yaml` (`@http.logger_decorator.Decorate`) |
| alias service | `internal/bootstrap/gendi.yaml` (`logger`), `internal/httpx/gendi.yaml` (`http.handler`), `cmd/api/gendi.yaml` (`app.*`) |
| public service + `Must…()` | binary-level aliases in `cmd/api/gendi.yaml` (`app.logger`, `app.http_server`) |
| module import of `stdlib/gendi.yaml` | `internal/bootstrap/gendi.yaml` |
| override imported service | `internal/bootstrap/gendi.yaml` (`stdlib.slog.handler` → json) |
| glob imports + `$this` | glob imports: `cmd/api/gendi.yaml`; `$this`: `internal/*/gendi.yaml`, `cmd/api/handler/gendi.yaml` |
| built-in SLogPass / ExposeAllPass, custom generator | `tools/gendi/main.go` |
