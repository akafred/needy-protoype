# ADR-004: Migration from Python to Go

**Status:** Accepted  
**Date:** 2026-02-07

## Context

The initial Needy prototype was built in Python for rapid iteration. As the system matured, we needed to address distribution challenges:

1. **Dependency Hell**: Python requires users to manage virtualenvs, pip, and correct Python versions
2. **Server Management**: Python implementation downloaded NATS server binary at runtime
3. **Cross-Platform Distribution**: Creating standalone executables in Python (via PyInstaller, etc.) is fragile
4. **Auto-Updates**: No standard mechanism for self-updating Python CLI tools

Users requested "a single distributable executable" that works across operating systems with automatic updates.

## Decision

We will rewrite Needy in **Go** for both CLI tools (`nd` and `ndadm`).

### Rationale

| Criterion | Python | Go | Rust | Swift |
|-----------|--------|----|----- |-------|
| Single binary | ❌ Requires runtime | ✅ Static binary | ✅ Static binary | ⚠️ macOS only |
| Cross-compilation | ❌ Complex | ✅ Built-in | ⚠️ Requires toolchains | ❌ macOS only |
| NATS integration | ⚠️ Client only | ✅ Embed server | ⚠️ Client only | ❌ No mature client |
| Self-update libraries | ❌ None standard | ✅ go-github-selfupdate | ✅ self_update crate | ⚠️ Sparkle (macOS) |
| Build time | ✅ None | ✅ Fast | ❌ Slow | ⚠️ Medium |
| Team familiarity | ✅ High | ⚠️ Medium | ❌ Low | ❌ Low |

**Go wins because:**

1. **Embeddable NATS Server**: The NATS server is written in Go. We can import it as a library and run it in-process. This eliminates the need to download external binaries.

2. **Cross-Platform by Default**: `GOOS=windows GOARCH=amd64 go build` produces a Windows executable from any platform.

3. **Static Binaries**: Go produces statically-linked executables with no runtime dependencies.

4. **Self-Update Ecosystem**: Libraries like `rhysd/go-github-selfupdate` integrate with GitHub Releases for seamless updates.

5. **GoReleaser**: Industry-standard tool for building and publishing multi-platform releases.

## Consequences

### Positive

- **Zero Dependencies**: Users download one binary. No Python, no virtualenv, no pip.
- **Embedded Server**: `ndadm start` launches the server instantly from within the executable.
- **Auto-Updates**: `nd self-update` checks GitHub Releases and updates in-place.
- **Faster Startup**: Go binaries start in milliseconds vs Python's import overhead.
- **Simpler CI/CD**: GoReleaser handles cross-compilation and release artifacts automatically.

### Negative

- **Learning Curve**: Team members familiar with Python need to learn Go idioms.
- **Test Migration**: Python scenario tests kept for validation, but eventually need Go equivalents.
- **Binary Size**: Go binaries are larger (~15MB for ndadm with embedded NATS) than pure Python.

### Neutral

- **Feature Parity**: All Python CLI commands preserved with identical interfaces.
- **Configuration Format**: `.needyconfig` JSON format unchanged.
- **Message Protocol**: Wire format unchanged (JSON over NATS).

## Implementation Notes

### Embedded NATS Server

```go
import "github.com/nats-io/nats-server/v2/server"

func NewServer(port int) (*Server, error) {
    opts := &server.Options{Port: port}
    ns, _ := server.NewServer(opts)
    go ns.Start()
    ns.ReadyForConnections(10 * time.Second)
    return &Server{ns: ns}, nil
}
```

### Self-Update

```go
import "github.com/rhysd/go-github-selfupdate/selfupdate"

latest, _, _ := selfupdate.DetectLatest("akafred/needy")
selfupdate.UpdateTo(latest.AssetURL, executablePath)
```

### Version Injection

GoReleaser injects version at build time:

```yaml
ldflags:
  - -X main.version={{.Version}}
```

## Verification

Python scenario tests (`tests/test_scenarios.py`) validate the Go implementation:

1. Build Go binaries: `go build ./cmd/nd && go build ./cmd/ndadm`
2. Run Python tests: `pytest tests/test_scenarios.py`
3. Tests invoke compiled binaries via subprocess

All 10 scenario tests pass with the Go implementation.
