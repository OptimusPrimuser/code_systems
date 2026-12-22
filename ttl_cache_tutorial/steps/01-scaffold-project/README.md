# Step 01: Scaffold Go Project

In this step, you create your working Go project folder with `go.mod`, a starter `cache.go` stub, and all four phased test suites.

## Key Ideas

### 1. What the Scaffold Gives You

The `apply.sh` script creates a ready-to-edit Go module so you can open it in VS Code and focus purely on implementing the cache:

| File | Purpose |
| --- | --- |
| `go.mod` | Go module definition (`go 1.22`, standard library only) |
| `cache.go` | Starter stub defining the exported types and method signatures |
| `phase1_basic_test.go` | Tests for Step 02 (`Set`, `Get`, `Delete`, `Len`, TTL expiry) |
| `phase2_cleanup_test.go` | Tests for Step 03 (background sweeper, idempotent `Close`) |
| `phase3_singleflight_test.go` | Tests for Step 04 (request coalescing, parallel keys, error handling) |
| `phase4_resilience_test.go` | Tests for Step 05 (cancel isolation, panic recovery, stress test) |

### 2. How Later Steps Find Your Project

When `apply.sh` runs, it saves your chosen directory, project name, and module path to `ttl_cache_tutorial/.tutorial.env`. Every later script reads that file automatically unless you override it with an environment variable or CLI flag.

Re-running `apply.sh` is safe: it skips any file that already exists so your work in `cache.go` is never overwritten.

## Your Task

Run the scaffold script from inside `ttl_cache_tutorial/`. When run in an interactive terminal, press Enter to accept defaults or enter your own values.

```bash
./steps/01-scaffold-project/apply.sh
```

To skip prompts and set options upfront:

```bash
./steps/01-scaffold-project/apply.sh --dir ~/work/my-cache --name my-cache --repo github.com/me/my-cache
```

Then open the generated folder in VS Code:

```bash
code ttl-cache
```

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/01-scaffold-project/test.sh
```

### Expected Output

```text
=== Step 01: Verifying Scaffolded Go Project ===
[PASS] File exists: .../go.mod
[PASS] File exists: .../cache.go
[PASS] File exists: .../phase1_basic_test.go
[PASS] File exists: .../phase2_cleanup_test.go
[PASS] File exists: .../phase3_singleflight_test.go
[PASS] File exists: .../phase4_resilience_test.go
[PASS] Project compiles with go test -c

Summary: 7 passed, 0 failed
```
