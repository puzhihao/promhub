# Docs

This directory stores generated Swagger assets and document notes.

## Files

- [docs.go](/D:/桌面/promhub/docs/docs.go): generated Swagger registration code
- [swagger.json](/D:/桌面/promhub/docs/swagger.json): OpenAPI JSON
- [swagger.yaml](/D:/桌面/promhub/docs/swagger.yaml): OpenAPI YAML

## Swagger UI

After the service starts, open:

`/swagger/index.html`

Local default example:

`http://127.0.0.1:8080/swagger/index.html`

## Regenerate

Use the helper script:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\gen-swagger.ps1
```

The script will:

- check `go`, `gofmt`, and `swag`
- regenerate Swagger output under `docs/`
- run formatting
- run `go build ./...`

## Notes

- Files under `docs/` are generated and should not be edited manually.
- Regenerate them after changing routes, request structs, or annotations.
