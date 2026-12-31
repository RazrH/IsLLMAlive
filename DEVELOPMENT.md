# Development and verification

Use **Go 1.27.5** (`go.mod` is the source of truth for local builds and CI).

## Dependencies and startup

- **Windows**: Go and Git. Release builds use `CGO_ENABLED=0` and require no C compiler; running `-race` on Windows requires a compatible GCC toolchain.
- **Linux**: Go, GCC, `pkg-config`, `libgtk-3-dev`, and `libayatana-appindicator3-dev` (plus a desktop session for native tray testing).
- **macOS**: Go and Xcode Command Line Tools.

Build and run locally:

```sh
GOFIPS140=v1.0.0 go build -o isllmalive.exe ./cmd/isllmalive
```

The binary reads `config.json` from its own directory. Run default-config checks inside an isolated temporary directory so any existing `config.json` remains intact.

## Checks and release builds

```sh
export GOFIPS140=v1.0.0 GODEBUG=fips140=off
gofmt -l .
go test -count=1 -mod=readonly ./...
go vet -mod=readonly ./...
go mod tidy -diff
go run golang.org/x/vuln/cmd/govulncheck@v1.7.0 -show verbose ./...
# Linux (or environment with CGO + C toolchain):
go test -race -count=1 -mod=readonly ./...
```

Windows release build (set environment variables using your shell's syntax):

```sh
GOFIPS140=v1.0.0 CGO_ENABLED=0 go build -trimpath -mod=readonly -ldflags "-s -w -H=windowsgui" -o isllmalive.exe ./cmd/isllmalive
```

The `Checks` workflow runs formatting, tests, `vet`, module hygiene, `govulncheck`, and Linux `-race`; cross-platform release artifacts are built separately by the `Build and Release` workflow on version tags.

Building with `GOFIPS140=v1.0.0` (Go Cryptographic Module v1.0.0) avoids Go 1.27's 32 MiB static DRBG buffer. `go.mod` keeps FIPS mode off at runtime (`godebug fips140=off`) while preserving standard TLS certificate checks and cryptographic randomness. Because frozen crypto modules expose a fixed API surface, re-run compatibility checks whenever upgrading providers or Go versions.

## Diagnostics and profiling

- **Default memory tuning**: The app defaults to `GOGC=25` (overridable via the `GOGC` environment variable). After each quiescent polling round, it closes idle HTTP connections and calls `debug.FreeOSMemory()`.
- **Diagnostics report**: Selecting **Open Diagnostics** from the tray menu writes `diagnostics.txt` next to `config.json`, containing live heap/runtime memory metrics, goroutine count, last poll duration, HTTP request count, and per-monitor status and errors.
- **On-demand pprof export**: Passing `--profile-dir <dir>` writes local `heap`, `allocs`, and `goroutine` pprof files to `<dir>` whenever diagnostics are opened. Keep exported profiles private, since heap snapshots may contain process data.
- **Automated sampling**: Passing `--metrics-file <new-file.jsonl>`, `--metrics-interval <duration>` (default `30s`), and optional `--run-for <duration>` writes periodic JSONL diagnostics to a new local file and exits cleanly after the requested duration.

Use `go test -bench=. -benchmem ./...` to measure parser and icon allocation behavior, and profile resident working set directly on a running release binary.

## Dependencies and conventions

Direct dependencies are `github.com/fsnotify/fsnotify`, `github.com/getlantern/systray`, `github.com/refraction-networking/utls`, and `golang.org/x/sys`. Run `go mod tidy -diff` and `govulncheck` when updating dependencies or the Go toolchain.

### Conventions

- Root application context uses `context.Background()`; tests use `t.Context()`.
- Worker batches use `sync.WaitGroup.Go`.
- Component aggregation uses explicit severity logic where confirmed faults take precedence over `Unknown`, and `Unknown` takes precedence over `Normal`.

### References

- [Effective Go](https://go.dev/doc/effective_go)
- [Go 1.24: testing.Context and B.Loop](https://go.dev/doc/go1.24)
- [Go 1.25: WaitGroup.Go](https://go.dev/doc/go1.25)
- [Modern Go guidelines](https://github.com/JetBrains/go-modern-guidelines)
- [Go vulnerability checking](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
