---
title: Regenerate bindings
description: Update the guest libraries and the API reference together.
---

The Go registry in `internal/host/api.go` selects methods from MyGo using reflection. The generator in `internal/generate` uses the same registry to write five libraries and TypeScript declarations under `bindings/` and the [API reference](/api). The builder embeds those files and the runtime adapters.

## Update MyGo

After changing the version in `go.mod`, run these commands from the repository root.

```sh
go mod tidy
go run ./internal/notices
go generate ./...
go test ./...
go test -tags desktop -count=1 -timeout=20m -run TestDesktop .
```

Review the generated diff before distributing an update. The smoke test requires a desktop session. It builds apps with and without permissions for six languages and checks a WebView round trip in each. The Ruby adapter uses the mygobind_ruby build tag so the CLI can choose compiler flags for the translated VM.

## Add an API

Methods on registered receivers with compatible signatures are picked up automatically. The registry also includes individual functions such as `NewWindow`. For a new receiver, add its instance to the receiver map. For an unsupported type, write a small Go adapter that takes and returns JSON-compatible values.

Variadic methods, native handles, functions with callback parameters that take arguments, and APIs that conflict with the host lifecycle are excluded. The generated libraries rely on the embedded host function and run inside mygobind apps.
