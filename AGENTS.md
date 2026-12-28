# Didit Go SDK

Read docs/DESIGN.md for the shared server SDK contract and CONTRIBUTING.md for spec sync, compatibility and releases. Keep core behavior and public features aligned across all seven SDKs.

Any public API, error, webhook or authentication change in `service-didit-verification` or `service-didit-auth` must update the OpenAPI documents in `mintlify-docs` in the same change set; the backend author follows the resulting spec-sync PRs through all seven SDKs, adding hand-written core changes where needed.

The root Go module uses only the standard library. examples/ is a separate module. Edit core, webhook/, authentication/, option/ and internal/ directly. For *_gen.go and *_gen_test.go, edit codegen/ or openapi/overlay.json and regenerate. Spec sync owns the upstream OpenAPI documents and vectors. release-please owns CHANGELOG.md and release tags.

```sh
go run ./codegen
go run ./codegen -check
go test -race ./...
go test -bench . -benchmem ./...
go vet ./...
staticcheck ./...
golangci-lint run
gofmt -l .
go build ./...
(cd examples && go vet ./...)
go test -coverpkg=./... -coverprofile=coverage.out ./...
go run ./internal/tools/corecover -min 90 coverage.out
```

Use synthetic fixtures and offline unit tests. Public API changes require tests, README updates and a conventional commit matching their semver impact.
