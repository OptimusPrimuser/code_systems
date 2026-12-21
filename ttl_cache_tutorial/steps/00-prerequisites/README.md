# Step 00: Prerequisites

Before scaffolding the Go project, verify that your machine has the tools needed to compile code and run the Go race detector.

## Key Ideas

### 1. Why Go 1.22 or Newer

This tutorial uses Go generics (`Cache[K, V]`), `atomic.Int32`, and `context.WithoutCancel` (introduced in Go 1.21). Go `1.22` or newer guarantees all of these are available in the standard library.

### 2. Why a C Compiler Is Needed

The verification scripts run `go test -race`. Go's race detector links a small C runtime library, so `CGO_ENABLED` must stay enabled and a C compiler (`gcc`, `clang`, or `cc`) must be installed.

## Your Task

Make sure these two tools work in your terminal:
- `go version` prints `go1.22` or newer
- `go env CGO_ENABLED` is not `0`, and `gcc`, `clang`, or `cc` is available in `PATH`

If `gcc` is missing on Ubuntu/Debian, install `build-essential`. On macOS, run `xcode-select --install`.

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/00-prerequisites/test.sh
```

### Expected Output

```text
=== Step 00: Checking Prerequisites ===
[PASS] Command available: go (/usr/local/go/bin/go)
[PASS] Go version is 1.22 or newer (found 1.26.8)
[PASS] CGO is enabled for -race (CGO_ENABLED=1)
[PASS] C compiler available: gcc (/usr/bin/gcc)
[PASS] Race detector smoke test passed

Summary: 5 passed, 0 failed
```
