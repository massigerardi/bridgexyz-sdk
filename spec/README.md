# Vendored Bridge OpenAPI spec

`bridge-openapi.json` is Bridge's public OpenAPI document, vendored byte for
byte as downloaded. It is the reference for every request and response shape
the SDK implements. `docs/SCHEMA-MAP.md` maps each in-scope operation in it to
its Go package and method.

- Source URL: `https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json`
- Fetched: 2026-12-01 (13:12 UTC)
- Size: 938,187 bytes

SHA-256: a5a7e14bc2d1d79e8bca1690b6254059c8d660d7c71d6c8c9cbaed3aa4eb6b50

The document declares `openapi: 3.0.2` and `info.version: "1"`. Bridge never
changes `info.version`, so it cannot identify a revision: the fetch date and
the SHA-256 above do.

## Checking for drift

`go run ./internal/cmd/specdrift` compares the vendored file with the current
`latest.json` for the operations in `docs/SCHEMA-MAP.md`. It is manual only and
never runs in CI (D-13). The command arrives with SPEC-03.

## Re-vendoring

Re-vendoring replaces `bridge-openapi.json` with a fresh, unmodified download
and, in the same commit, updates the fetch date and the `SHA-256:` line in this
README and the expected hash constant in `TestVendoredSpec`
(`internal/schemamap/schemamap_test.go`).
