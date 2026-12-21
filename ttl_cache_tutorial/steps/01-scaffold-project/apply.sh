#!/usr/bin/env bash
set -euo pipefail

ORIG_ENV_PROJECT_NAME="${PROJECT_NAME:-}"
ORIG_ENV_PROJECT_DIR="${PROJECT_DIR:-}"
ORIG_ENV_REPO="${REPO:-}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

Options:
  --name NAME                Project name (lowercase letters, digits, '-'; default: $PROJECT_NAME)
  --dir PATH                 Target project directory (default: $PROJECT_DIR)
  --repo MODULE              Go module path (default: $REPO)
  -h, --help                 Show this help message

Precedence: CLI flag > environment variable > .tutorial.env > default

Examples:
  $(basename "$0")
  $(basename "$0") --dir ~/work/my-cache --name my-cache
  $(basename "$0") --dir ~/work/my-cache --name my-cache --repo github.com/me/my-cache
EOF
}

flag_name=""
flag_dir=""
flag_repo=""
flag_name_set=0
flag_dir_set=0
flag_repo_set=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --name)
      [[ $# -ge 2 ]] || fail "--name requires a value"
      flag_name="$2"
      flag_name_set=1
      shift 2
      ;;
    --dir)
      [[ $# -ge 2 ]] || fail "--dir requires a path"
      flag_dir="$2"
      flag_dir_set=1
      shift 2
      ;;
    --repo)
      [[ $# -ge 2 ]] || fail "--repo requires a Go module path"
      flag_repo="$2"
      flag_repo_set=1
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      fail "Unknown argument: $1 (see --help)"
      ;;
  esac
done

resolve_config

ask() {
  local var_name="$1"
  local prompt="$2"
  local default_val="$3"
  local ans=""
  read -r -p "${prompt} [${default_val}]: " ans || true
  if [[ -z "$ans" ]]; then
    ans="$default_val"
  fi
  printf -v "$var_name" '%s' "$ans"
}

step_header "Step 01: Scaffolding Go Project"

old_name="$PROJECT_NAME"
default_dir_pattern="$TUTORIAL_ROOT/$old_name"
default_repo_pattern="example.com/$old_name"

if [[ "$flag_name_set" -eq 1 ]]; then
  PROJECT_NAME="$flag_name"
elif [[ -t 0 ]]; then
  ask PROJECT_NAME "Project name (lowercase alphanumeric and '-')" "$PROJECT_NAME"
fi

if [[ "$flag_dir_set" -eq 0 && "$PROJECT_DIR" == "$default_dir_pattern" ]]; then
  PROJECT_DIR="$TUTORIAL_ROOT/$PROJECT_NAME"
fi
if [[ "$flag_repo_set" -eq 0 && "$REPO" == "$default_repo_pattern" ]]; then
  REPO="example.com/$PROJECT_NAME"
fi

if [[ "$flag_dir_set" -eq 1 ]]; then
  PROJECT_DIR="$flag_dir"
elif [[ -t 0 ]]; then
  ask PROJECT_DIR "Project directory" "$PROJECT_DIR"
fi

if [[ "$flag_repo_set" -eq 1 ]]; then
  REPO="$flag_repo"
elif [[ -t 0 ]]; then
  ask REPO "Go module path" "$REPO"
fi

if ! validate_project_name "$PROJECT_NAME"; then
  fail "Invalid project name '$PROJECT_NAME': use lowercase letters, digits and '-', must start/end with an alphanumeric character, max 63 chars"
fi

if [[ -z "$REPO" || "$REPO" =~ [[:space:]] ]]; then
  fail "Invalid Go module path '$REPO': must be non-empty and contain no spaces"
fi

dir="$(_abs_path "$PROJECT_DIR")"
[[ -n "$dir" ]] || fail "Project directory cannot be empty"
mkdir -p "$dir"
dir="$(cd "$dir" && pwd)"

if [[ -f "$dir/go.mod" ]]; then
  existing_repo="$(awk '/^module /{print $2; exit}' "$dir/go.mod" | tr -d '\r')"
  if [[ -n "$existing_repo" && "$existing_repo" != "$REPO" ]]; then
    warn "Existing go.mod in $dir has module '$existing_repo' (using it instead of '$REPO')"
    REPO="$existing_repo"
  fi
  info "go.mod already exists at $dir/go.mod; keeping it."
else
  info "Creating go.mod (module '$REPO', go 1.22) in $dir"
  cat > "$dir/go.mod" <<EOF
module $REPO

go 1.22
EOF
fi

if [[ -f "$dir/cache.go" ]]; then
  info "cache.go already exists at $dir/cache.go; keeping your edits."
else
  info "Writing starter stub $dir/cache.go"
  cat > "$dir/cache.go" <<'EOF'
package ttlcache

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrNotImplemented is returned by starter stubs until you implement them.
var ErrNotImplemented = errors.New("not implemented")

// Loader fetches a value for a missing or expired cache key.
type Loader[V any] func(ctx context.Context) (V, error)

type entry[V any] struct {
	val       V
	expiresAt time.Time
}

// Cache is a generic, thread-safe in-memory TTL cache with optional background
// cleanup and per-key singleflight coalescing.
type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]entry[V]
}

// New creates a Cache. When cleanupInterval > 0, start a background sweeper
// goroutine in Step 03.
func New[K comparable, V any](cleanupInterval time.Duration) *Cache[K, V] {
	return &Cache[K, V]{}
}

// Set stores val under key for ttl. Remove any existing key when ttl <= 0.
func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration) {
	// Step 02: implement Set
}

// Get returns the cached value for key if present and unexpired.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// Step 02: implement Get with lazy expiry
	var zero V
	return zero, false
}

// Delete removes key from the cache if present.
func (c *Cache[K, V]) Delete(key K) {
	// Step 02: implement Delete
}

// Len returns the number of currently unexpired entries.
func (c *Cache[K, V]) Len() int {
	// Step 02: implement Len
	return 0
}

// Close stops the background cleanup goroutine (if running) and waits for it
// to exit. Close must be idempotent and safe to call concurrently.
func (c *Cache[K, V]) Close() {
	// Step 03: implement Close
}

// GetOrLoad returns a cached value when available or calls loader once for all
// concurrent misses on the same key.
func (c *Cache[K, V]) GetOrLoad(ctx context.Context, key K, ttl time.Duration, loader Loader[V]) (V, error) {
	// Step 04 & Step 05: implement singleflight loading, cancel isolation, and panic recovery
	var zero V
	return zero, ErrNotImplemented
}
EOF
fi

for test_file in \
  phase1_basic_test.go \
  phase2_cleanup_test.go \
  phase3_singleflight_test.go \
  phase4_resilience_test.go; do
  if [[ -f "$dir/$test_file" ]]; then
    info "$test_file already exists; keeping it."
  else
    cp "$TUTORIAL_ROOT/solution/$test_file" "$dir/$test_file"
    info "Copied $test_file"
  fi
done

{
  echo "# Generated by steps/01-scaffold-project/apply.sh"
  printf 'CFG_PROJECT_DIR=%q\n' "$dir"
  printf 'CFG_PROJECT_NAME=%q\n' "$PROJECT_NAME"
  printf 'CFG_REPO=%q\n' "$REPO"
} > "$TUTORIAL_CONFIG"

if [[ -n "$ORIG_ENV_PROJECT_NAME" && "$ORIG_ENV_PROJECT_NAME" != "$PROJECT_NAME" ]]; then
  warn "Environment variable PROJECT_NAME='$ORIG_ENV_PROJECT_NAME' will override saved config ('$PROJECT_NAME') in later steps."
fi
if [[ -n "$ORIG_ENV_PROJECT_DIR" && "$ORIG_ENV_PROJECT_DIR" != "$dir" ]]; then
  warn "Environment variable PROJECT_DIR='$ORIG_ENV_PROJECT_DIR' will override saved config ('$dir') in later steps."
fi
if [[ -n "$ORIG_ENV_REPO" && "$ORIG_ENV_REPO" != "$REPO" ]]; then
  warn "Environment variable REPO='$ORIG_ENV_REPO' will override saved config ('$REPO') in later steps."
fi

_FLAG_PROJECT_NAME="$PROJECT_NAME"
_FLAG_PROJECT_DIR="$dir"
_FLAG_REPO="$REPO"
resolve_config

info "Saved tutorial configuration to $TUTORIAL_CONFIG:"
info "  Project dir     : $PROJECT_DIR"
info "  Project name    : $PROJECT_NAME"
info "  Go module (repo): $REPO"
info "Open in VS Code : code \"$PROJECT_DIR\""

pass "Go project scaffolded at $dir"
