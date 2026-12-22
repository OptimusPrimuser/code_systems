# Step 06: Cleanup & Next Steps

In this step, you decide whether to keep your finished Go project or remove the generated files and `.tutorial.env`.

## Key Ideas

### 1. Safe Defaults for Cleanup

By default, `cleanup.sh` runs with `--keep-project` so it never deletes your code by accident. Pass `--purge` only when you want to delete the generated project directory and `.tutorial.env`.

Even with `--purge`, the script refuses to delete any folder unless both `go.mod` and `cache.go` exist inside it and the path is not `/`, `$HOME`, or the tutorial root directory.

## Your Task

Keep your project (default):

```bash
./steps/06-cleanup/cleanup.sh
```

Or remove the generated project and `.tutorial.env`:

```bash
./steps/06-cleanup/cleanup.sh --purge
```

## Verification

From inside `ttl_cache_tutorial/`:

```bash
./steps/06-cleanup/test.sh
```

Pass `--expect-purged` if you ran `cleanup.sh --purge`:

```bash
./steps/06-cleanup/test.sh --expect-purged
```

### Expected Output

```text
=== Step 06: Verifying Cleanup State ===
[PASS] Project directory kept at ...
[PASS] File exists: .../go.mod

Summary: 2 passed, 0 failed
```

## Optional Extensions to Try Next

- **Bounded capacity (LRU or LFU)**: Evict the least-recently-used or least-frequently-used key when `items` hits a configured limit.
- **Sharded locks**: Split `items` into `N` shards keyed by hash to reduce mutex contention under heavy write load.
- **Stale-while-revalidate**: Serve a slightly expired value immediately while refreshing it in the background.
- **Metrics hooks**: Track cache hits, misses, coalesced waits, evictions, and loader panics with atomic counters.
