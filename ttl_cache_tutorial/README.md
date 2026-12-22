# Thread-Safe TTL Cache + Singleflight Tutorial (Go)

A hands-on guide to building a concurrent, in-memory **TTL cache** with **singleflight** request coalescing in pure **Go** (standard library only).

In this tutorial, you build **`ttl-cache`**. Your package stores values with expiration times and automatically:

- Serves concurrent reads and writes safely without data races
- Removes expired entries lazily on read and proactively with a background sweeper
- Shuts down its background goroutine cleanly with an idempotent `Close()`
- Coalesces concurrent misses for the same key so only one expensive load runs at a time
- Isolates caller cancellation and recovers loader panics so waiting peers never hang

## How the Cache and Singleflight Work

A **TTL** (time to live) sets how long an item stays valid after it is written. **Singleflight** means that when many callers ask for the same missing key at once, only one load runs and every waiting caller shares the result.

```mermaid
graph LR
  Caller[Caller GetOrLoad] -->|1 check cache| Map[Items Map with TTL]
  Map -->|fresh hit| Caller
  Map -->|miss or expired| Flight[Inflight Map]
  Flight -->|already running| Wait[Wait on done channel or ctx]
  Flight -->|first caller| Worker[Detached Loader Goroutine]
  Worker -->|recover panic and store if ok| Map
  Worker -->|delete inflight and close done| Wait
  Wait --> Caller
```

If your viewer does not render Mermaid, here is the same flow:

```text
  Caller.GetOrLoad(ctx, key, ttl, loader)
       |
       +--> 1. Check items map (under lock)
       |         +-- fresh hit  --> return value immediately
       |         +-- miss/stale --> check inflight map
       |
       +--> 2. Inflight map
                 +-- already running --> unlock, wait on done channel or ctx.Done()
                 +-- first caller    --> insert call, unlock, start detached goroutine
                                              |
                                              +-- run loader(context.WithoutCancel(ctx))
                                              +-- recover() any panic into an error
                                              +-- lock: remove inflight, store value if err == nil
                                              +-- unlock and close(done) to wake all waiters
```

## Fixed Names & Defaults

| Setting | Default Value | Env Var / Flag |
| --- | --- | --- |
| Project Name | `ttl-cache` (chosen in Step 01) | `PROJECT_NAME` / `--name` |
| Project Directory | `ttl_cache_tutorial/<project-name>` (chosen in Step 01) | `PROJECT_DIR` / `--dir` |
| Go Module | `example.com/<project-name>` | `REPO` / `--repo` |

> **Note:** Examples in this guide use the default name `ttl-cache`. If you pick your own name in Step 01, all later scripts read it from `.tutorial.env` automatically.

## Prerequisites

You need Linux, macOS, or WSL2 on Windows with:
- **Go** `>= 1.22`
- A working C compiler (`gcc`, `clang`, or `cc`) with `CGO_ENABLED` enabled so `go test -race` can run

See [Step 00: Prerequisites](steps/00-prerequisites/README.md) for checks.

## Tutorial Steps

Each step folder has a `README.md` (what to do and why) and a `test.sh` script to check your work. Setup and cleanup steps also include `apply.sh` or `cleanup.sh`.

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 00 | [Prerequisites](steps/00-prerequisites/README.md) | — | [`test.sh`](steps/00-prerequisites/test.sh) |
| 01 | [Scaffold Go Project](steps/01-scaffold-project/README.md) | [`apply.sh`](steps/01-scaffold-project/apply.sh) | [`test.sh`](steps/01-scaffold-project/test.sh) |
| 02 | [Basic TTL Cache & Lazy Expiry](steps/02-basic-ttl-cache/README.md) | — (you write the code) | [`test.sh`](steps/02-basic-ttl-cache/test.sh) |
| 03 | [Background Cleanup & Safe Close](steps/03-background-cleanup/README.md) | — (you write the code) | [`test.sh`](steps/03-background-cleanup/test.sh) |
| 04 | [Singleflight Loading](steps/04-singleflight-load/README.md) | — (you write the code) | [`test.sh`](steps/04-singleflight-load/test.sh) |
| 05 | [Resilience & Race Stress Testing](steps/05-resilience-and-stress/README.md) | — (you write the code) | [`test.sh`](steps/05-resilience-and-stress/test.sh) |
| 06 | [Cleanup & Next Steps](steps/06-cleanup/README.md) | [`cleanup.sh`](steps/06-cleanup/cleanup.sh) | [`test.sh`](steps/06-cleanup/test.sh) |

## Running the Tutorial

### Option A: Go Step-by-Step in VS Code (Recommended)

From inside `ttl_cache_tutorial/`:

```bash
./steps/00-prerequisites/test.sh
./steps/01-scaffold-project/apply.sh
./steps/01-scaffold-project/test.sh
code ttl-cache
```

Work through Steps **02, 03, 04, and 05** by editing `cache.go` in VS Code and running each step's `test.sh` script to verify your progress.

### Option B: Run with `run-all.sh`

From inside `ttl_cache_tutorial/`:

```bash
./run-all.sh
```

`run-all.sh` runs each step's setup script (if present) followed by `test.sh`. It stops on coding steps (**02–05**) until your code passes that phase. Once a step passes, continue with `--from NN` or re-run one step with `--only NN`:

```bash
./run-all.sh --from 03
./run-all.sh --only 05
```

When run in a terminal, Step 01 prompts for your project name, directory, and Go module path. To skip the prompts and pass them upfront:

```bash
PROJECT_NAME=my-cache PROJECT_DIR=/tmp/my-cache ./run-all.sh
```

### Script Options

Every `apply.sh`, `test.sh`, `cleanup.sh`, and `run-all.sh` script accepts the same common flags (run any script with `--help` to see them):

| Flag | Description |
| --- | --- |
| `--dir PATH` | Target project directory |
| `--name NAME` | Project name (lowercase letters, digits, and `-`) |
| `--repo MODULE` | Go module path |
| `-h`, `--help` | Show help and defaults |

**Which wins when more than one is set:** `CLI flag > environment variable > .tutorial.env > default`

Examples:

```bash
./steps/01-scaffold-project/apply.sh --dir ~/work/my-cache --name my-cache --repo github.com/me/my-cache
./steps/02-basic-ttl-cache/test.sh --dir ~/work/my-cache
./run-all.sh --only 05 --dir ~/work/my-cache
```

## Reference Solutions (Optional Spoilers)

Try solving each coding step using the guide first. If you get stuck, the reference implementation and phased test suites live under [`solution/`](solution/):
- [`solution/cache.go`](solution/cache.go)
- [`solution/phase1_basic_test.go`](solution/phase1_basic_test.go)
- [`solution/phase2_cleanup_test.go`](solution/phase2_cleanup_test.go)
- [`solution/phase3_singleflight_test.go`](solution/phase3_singleflight_test.go)
- [`solution/phase4_resilience_test.go`](solution/phase4_resilience_test.go)

## Troubleshooting

- **`go test -race` fails with `cgo: C compiler "gcc" not found`**: Install a C compiler (for example `build-essential` on Debian/Ubuntu or Xcode Command Line Tools on macOS) and ensure `CGO_ENABLED` is not set to `0`.
- **Deadlock in Step 04 (`timed out waiting for key B loader`)**: Your mutex is still locked while `loader` runs. Unlock before calling `loader`, then lock again when storing the result and removing the in-flight entry.
- **Goroutine leak detected in Step 03**: Make sure your background loop calls `defer ticker.Stop()` and `defer wg.Done()`, exits when `ctx.Done()` (or `stopCh`) closes, and `Close()` calls `wg.Wait()`.
- **Waiters hang forever when a loader panics in Step 05**: Put panic recovery inside the loader goroutine's `defer`, remove the `inflight` entry, and always close `done` in that same `defer`.
- **Starter stub still failing Step 02**: Expected! Step 02 verifies real map and lock usage and runs `TestPhase1_*` with `-race`.
