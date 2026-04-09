# PromHub

PromHub is an aggregation and alerting service for Prometheus-based environments.
It groups multiple real datasources into one virtual datasource, exposes a unified
query entry, and adds alert rule evaluation, alert instance management, and
multi-channel notification delivery.

## Features

- Aggregate multiple Prometheus datasources behind one query endpoint
- Manage real datasources and virtual datasources
- Manage alert rules and active alerts
- Support `webhook`, `wecom`, and `dingtalk` receivers
- Support auth for virtual datasource access
- Built-in Swagger UI at `/swagger/index.html`

## Project Layout

- `cmd/`: application entrypoint and startup wiring
- `api/server/router/`: HTTP routes, request binding, Swagger annotations
- `api/httputils/`: shared HTTP response helpers
- `pkg/controller/`: business orchestration layer
- `pkg/db/`: GORM access layer and models
- `pkg/prom/`: Prometheus client and virtual aggregation logic
- `pkg/alerting/`: rule evaluation and notification delivery
- `pkg/types/`: request and response structs
- `config/`: local config files
- `docs/`: generated Swagger assets and doc notes
- `scripts/`: developer helper scripts

## Quick Start

1. Prepare MySQL and make sure the connection config is valid.
2. Copy [config/config.example.yaml](/D:/桌面/promhub/config/config.example.yaml) to `config/config.yaml`.
3. Update the copied `config/config.yaml`.
4. Start the service from [cmd/main.go](/D:/桌面/promhub/cmd/main.go).
5. After startup, check:
   - health: `/healthz`
   - swagger: `/swagger/index.html`

## Swagger

- UI: `http://127.0.0.1:8080/swagger/index.html`
- JSON: [docs/swagger.json](/D:/桌面/promhub/docs/swagger.json)
- YAML: [docs/swagger.yaml](/D:/桌面/promhub/docs/swagger.yaml)
- regen script: [scripts/gen-swagger.ps1](/D:/桌面/promhub/scripts/gen-swagger.ps1)

More details are in [docs/README.md](/D:/桌面/promhub/docs/README.md).

## Config Example

```yaml
app:
  host: 0.0.0.0
  port: 8080

logging:
  level: info

mysql:
  host: 127.0.0.1
  port: 3306
  user: root
  password: your-password
  name: promhub
```

Supported log levels:

- `debug`
- `info`
- `warn`
- `error`

Tracked template file:

- [config/config.example.yaml](/D:/桌面/promhub/config/config.example.yaml)

## Development Notes

- Swagger docs are generated from code annotations.
- If routes, request structs, or annotations change, regenerate Swagger docs.
- `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml` are generated files.
