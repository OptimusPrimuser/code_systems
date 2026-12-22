#!/usr/bin/env bash
# Shared helper library for ttl_cache_tutorial scripts.
# Sourced by run-all.sh and every step script.

set -euo pipefail

_ENV_PROJECT_NAME="${PROJECT_NAME:-}"
_ENV_PROJECT_DIR="${PROJECT_DIR:-}"
_ENV_REPO="${REPO:-}"

_FLAG_PROJECT_NAME=""
_FLAG_PROJECT_DIR=""
_FLAG_REPO=""
REMAINING_ARGS=()
SCRIPT_EXTRA_USAGE=""

TUTORIAL_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export TUTORIAL_ROOT

TUTORIAL_CONFIG="$TUTORIAL_ROOT/.tutorial.env"
export TUTORIAL_CONFIG
CFG_PROJECT_DIR=""
CFG_PROJECT_NAME=""
CFG_REPO=""
if [[ -f "$TUTORIAL_CONFIG" ]]; then
  # shellcheck source=/dev/null
  source "$TUTORIAL_CONFIG"
fi

# NOTE: Project-specific variables are deliberately NOT exported. If they were,
# run-all.sh would pass stale defaults to later steps and override the config
# written by Step 01. User-exported env vars still win via _ENV_*.
resolve_config() {
  PROJECT_NAME="${_FLAG_PROJECT_NAME:-${_ENV_PROJECT_NAME:-${CFG_PROJECT_NAME:-ttl-cache}}}"
  PROJECT_DIR="${_FLAG_PROJECT_DIR:-${_ENV_PROJECT_DIR:-${CFG_PROJECT_DIR:-$TUTORIAL_ROOT/$PROJECT_NAME}}}"
  REPO="${_FLAG_REPO:-${_ENV_REPO:-${CFG_REPO:-example.com/$PROJECT_NAME}}}"
}

resolve_config

PASS_COUNT=0
FAIL_COUNT=0

if [[ -t 1 ]]; then
  _COLOR_GREEN=$'\033[0;32m'
  _COLOR_RED=$'\033[0;31m'
  _COLOR_YELLOW=$'\033[0;33m'
  _COLOR_BLUE=$'\033[0;34m'
  _COLOR_BOLD=$'\033[1m'
  _COLOR_RESET=$'\033[0m'
else
  _COLOR_GREEN=""
  _COLOR_RED=""
  _COLOR_YELLOW=""
  _COLOR_BLUE=""
  _COLOR_BOLD=""
  _COLOR_RESET=""
fi

info() {
  printf '%s[INFO]%s %s\n' "$_COLOR_BLUE" "$_COLOR_RESET" "$*"
}

warn() {
  printf '%s[WARN]%s %s\n' "$_COLOR_YELLOW" "$_COLOR_RESET" "$*" >&2
}

pass() {
  PASS_COUNT=$((PASS_COUNT + 1))
  printf '%s[PASS]%s %s\n' "$_COLOR_GREEN" "$_COLOR_RESET" "$*"
}

fail() {
  FAIL_COUNT=$((FAIL_COUNT + 1))
  printf '%s[FAIL]%s %s\n' "$_COLOR_RED" "$_COLOR_RESET" "$*" >&2
  exit 1
}

step_header() {
  printf '\n%s=== %s ===%s\n' "$_COLOR_BOLD" "$*" "$_COLOR_RESET"
}

summarize_tests() {
  printf '\n%sSummary:%s %d passed, %d failed\n' "$_COLOR_BOLD" "$_COLOR_RESET" "$PASS_COUNT" "$FAIL_COUNT"
  if [[ "$FAIL_COUNT" -ne 0 ]]; then
    return 1
  fi
}

require_cmd() {
  local cmd
  for cmd in "$@"; do
    if command -v "$cmd" >/dev/null 2>&1; then
      pass "Command available: $cmd ($(command -v "$cmd"))"
    else
      fail "Required command not found in PATH: $cmd"
    fi
  done
}

validate_project_name() {
  [[ "$1" =~ ^[a-z0-9]([-a-z0-9]*[a-z0-9])?$ ]] && (( ${#1} <= 63 ))
}

_abs_path() {
  local p="$1"
  p="${p/#\~/$HOME}"
  if [[ "$p" != /* ]]; then
    p="$PWD/$p"
  fi
  printf '%s\n' "$p"
}

common_usage() {
  cat <<EOF
Common options:
  --dir PATH                 Target project directory (default: $PROJECT_DIR)
  --name NAME                Project name (lowercase letters, digits, '-'; default: $PROJECT_NAME)
  --repo MODULE              Go module path (default: $REPO)
  -h, --help                 Show this help message

Precedence: CLI flag > environment variable > .tutorial.env > default
EOF
}

_print_usage() {
  printf 'Usage: %s [options]\n\n' "$(basename "$0")"
  if [[ -n "${SCRIPT_EXTRA_USAGE:-}" ]]; then
    printf 'Script options:\n%s\n\n' "$SCRIPT_EXTRA_USAGE"
  fi
  common_usage
}

parse_common_args() {
  REMAINING_ARGS=()
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dir)
        [[ $# -ge 2 ]] || fail "--dir requires a path"
        _FLAG_PROJECT_DIR="$(_abs_path "$2")"
        shift 2
        ;;
      --name)
        [[ $# -ge 2 ]] || fail "--name requires a value"
        _FLAG_PROJECT_NAME="$2"
        shift 2
        ;;
      --repo)
        [[ $# -ge 2 ]] || fail "--repo requires a Go module path"
        _FLAG_REPO="$2"
        shift 2
        ;;
      -h|--help)
        _print_usage
        exit 0
        ;;
      *)
        REMAINING_ARGS+=("$1")
        shift
        ;;
    esac
  done

  if [[ -n "$_FLAG_PROJECT_NAME" ]] && ! validate_project_name "$_FLAG_PROJECT_NAME"; then
    fail "Invalid project name '$_FLAG_PROJECT_NAME': use lowercase letters, digits and '-', must start/end with an alphanumeric character, max 63 chars"
  fi

  resolve_config
}

parse_common_args_strict() {
  parse_common_args "$@"
  if [[ ${#REMAINING_ARGS[@]} -gt 0 ]]; then
    fail "Unknown argument: ${REMAINING_ARGS[0]} (see --help)"
  fi
}

require_project() {
  if [[ ! -f "$PROJECT_DIR/go.mod" || ! -f "$PROJECT_DIR/cache.go" ]]; then
    fail "Go project not found at $PROJECT_DIR (missing go.mod or cache.go). Run steps/01-scaffold-project/apply.sh first (or pass --dir)."
  fi
}

assert_file_exists() {
  local path="$1"
  if [[ -f "$path" ]]; then
    pass "File exists: $path"
  else
    fail "Expected file not found: $path"
  fi
}

assert_contains() {
  local file="$1"
  local pattern="$2"
  assert_file_exists "$file"
  if grep -Fq -- "$pattern" "$file"; then
    pass "File $file contains '$pattern'"
  else
    fail "File $file does not contain expected text: '$pattern'"
  fi
}

assert_not_contains() {
  local file="$1"
  local pattern="$2"
  assert_file_exists "$file"
  if grep -Fq -- "$pattern" "$file"; then
    fail "File $file must not contain: '$pattern'"
  else
    pass "File $file does not contain '$pattern'"
  fi
}

assert_eq() {
  local expected="$1"
  local actual="$2"
  local msg="${3:-values match}"
  if [[ "$expected" == "$actual" ]]; then
    pass "$msg (expected='$expected', actual='$actual')"
  else
    fail "$msg (expected='$expected', actual='$actual')"
  fi
}
