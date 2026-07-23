# gendi-example-app

A realistic HTTP task-tracker service wired end-to-end by
[gendi](https://github.com/gendi-org/gendi). It is the flagship demo: one real
service, not a gallery of snippets.

## Run

```bash
docker run -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:18-alpine
cp .env.example .env
make generate && make run
```

## gendi feature map

_Filled in Task 12._
