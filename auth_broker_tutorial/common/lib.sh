#!/usr/bin/env bash
# Shared helper library for auth_broker_tutorial scripts.
# Sourced by run-all.sh, common/keycloak.sh, common/e2e.sh, and every step script.

set -euo pipefail

_ENV_PROJECT_NAME="${PROJECT_NAME:-}"
_ENV_PROJECT_DIR="${PROJECT_DIR:-}"
_ENV_REPO="${REPO:-}"
_ENV_IMG="${IMG:-}"
_ENV_OPERATOR_NS="${OPERATOR_NS:-}"
_ENV_MANAGER_DEPLOY="${MANAGER_DEPLOY:-}"
_ENV_CONTAINER_TOOL="${CONTAINER_TOOL:-}"
_ENV_CLUSTER_NAME="${CLUSTER_NAME:-}"
_ENV_KIND_EXPERIMENTAL_PROVIDER="${KIND_EXPERIMENTAL_PROVIDER:-}"

_FLAG_PROJECT_NAME=""
_FLAG_PROJECT_DIR=""
_FLAG_REPO=""
_FLAG_IMG=""
_FLAG_CLUSTER_NAME=""
_FLAG_CONTAINER_TOOL=""
REMAINING_ARGS=()
SCRIPT_EXTRA_USAGE=""
_DETECTED_TOOL=""

TUTORIAL_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export TUTORIAL_ROOT

TUTORIAL_CONFIG="$TUTORIAL_ROOT/.tutorial.env"
export TUTORIAL_CONFIG
CFG_PROJECT_DIR=""; CFG_PROJECT_NAME=""; CFG_REPO=""
if [[ -f "$TUTORIAL_CONFIG" ]]; then
  # shellcheck source=/dev/null
  source "$TUTORIAL_CONFIG"
fi

detect_container_tool() {
  if [[ -n "$_DETECTED_TOOL" ]]; then
    printf '%s\n' "$_DETECTED_TOOL"
    return 0
  fi
  # Prefer a real Docker; the podman-docker shim reports "podman" in --version.
  if command -v docker >/dev/null 2>&1 && ! docker --version 2>/dev/null | grep -qi podman; then
    echo docker
  elif command -v podman >/dev/null 2>&1; then
    echo podman
  else
    echo docker
  fi
}
_DETECTED_TOOL="$(detect_container_tool)"

# NOTE: Project-specific variables are deliberately NOT exported. If they were,
# run-all.sh would pass stale defaults to later steps and override the config
# written by Step 03. User-exported env vars still win via _ENV_*.
resolve_config() {
  PROJECT_NAME="${_FLAG_PROJECT_NAME:-${_ENV_PROJECT_NAME:-${CFG_PROJECT_NAME:-auth-broker}}}"
  PROJECT_DIR="${_FLAG_PROJECT_DIR:-${_ENV_PROJECT_DIR:-${CFG_PROJECT_DIR:-$TUTORIAL_ROOT/$PROJECT_NAME}}}"
  REPO="${_FLAG_REPO:-${_ENV_REPO:-${CFG_REPO:-example.com/$PROJECT_NAME}}}"

  CONTAINER_TOOL="${_FLAG_CONTAINER_TOOL:-${_ENV_CONTAINER_TOOL:-$_DETECTED_TOOL}}"
  case "$CONTAINER_TOOL" in
    docker|podman) ;;
    *) printf '[FAIL] CONTAINER_TOOL must be docker or podman (got %s)\n' "$CONTAINER_TOOL" >&2; exit 1 ;;
  esac
  export CONTAINER_TOOL

  local default_img
  if [[ "$CONTAINER_TOOL" == "podman" ]]; then
    # kind reads this for every command (create/get/load/delete)
    export KIND_EXPERIMENTAL_PROVIDER="${_ENV_KIND_EXPERIMENTAL_PROVIDER:-podman}"
    default_img="localhost/${PROJECT_NAME}:v0.1.0"
  else
    if [[ -z "$_ENV_KIND_EXPERIMENTAL_PROVIDER" ]]; then
      unset KIND_EXPERIMENTAL_PROVIDER
    else
      export KIND_EXPERIMENTAL_PROVIDER="$_ENV_KIND_EXPERIMENTAL_PROVIDER"
    fi
    default_img="${PROJECT_NAME}:v0.1.0"
  fi

  IMG="${_FLAG_IMG:-${_ENV_IMG:-$default_img}}"
  OPERATOR_NS="${_ENV_OPERATOR_NS:-${PROJECT_NAME}-system}"
  MANAGER_DEPLOY="${_ENV_MANAGER_DEPLOY:-${PROJECT_NAME}-controller-manager}"
  export CLUSTER_NAME="${_FLAG_CLUSTER_NAME:-${_ENV_CLUSTER_NAME:-auth-broker-tutorial}}"
}

resolve_config
export IDP_NS="${IDP_NS:-idp-system}"
export DEMO_NS="${DEMO_NS:-broker-demo}"
export KEYCLOAK_CONTAINER="${KEYCLOAK_CONTAINER:-auth-broker-keycloak}"
export KEYCLOAK_IMAGE="${KEYCLOAK_IMAGE:-quay.io/keycloak/keycloak:26.0}"
export KEYCLOAK_URL="${KEYCLOAK_URL:-http://127.0.0.1:8080}"
export KEYCLOAK_ADMIN="${KEYCLOAK_ADMIN:-admin}"
export KEYCLOAK_ADMIN_PASSWORD="${KEYCLOAK_ADMIN_PASSWORD:-admin}"
export KEYCLOAK_REALM="${KEYCLOAK_REALM:-broker-demo}"

PASS_COUNT=0
FAIL_COUNT=0
LOCAL_MANAGER_PID=""
LOCAL_KUBECONFIG=""
LOCAL_MANAGER_LOG="${LOCAL_MANAGER_LOG:-/tmp/auth-broker-local.log}"
KC_PF_PID=""
KC_PF_LOG="${KC_PF_LOG:-/tmp/auth-broker-kc-pf.log}"
KC_PF_PORT="${KC_PF_PORT:-18080}"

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
  # DNS-1123 label, which Kubebuilder requires.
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
  --name NAME                Project name (DNS-1123 label; default: $PROJECT_NAME)
  --repo MODULE              Go module path (default: $REPO)
  --cluster NAME             Kind cluster name (default: $CLUSTER_NAME)
  --img IMAGE                Operator container image (default: $IMG)
  --container-tool TOOL      Container runtime: docker or podman (default: $CONTAINER_TOOL)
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
      --cluster)
        [[ $# -ge 2 ]] || fail "--cluster requires a cluster name"
        _FLAG_CLUSTER_NAME="$2"
        shift 2
        ;;
      --img)
        [[ $# -ge 2 ]] || fail "--img requires an image reference"
        _FLAG_IMG="$2"
        shift 2
        ;;
      --container-tool)
        [[ $# -ge 2 ]] || fail "--container-tool requires docker or podman"
        _FLAG_CONTAINER_TOOL="$2"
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

require_go_project() {
  if [[ ! -f "$PROJECT_DIR/go.mod" ]]; then
    fail "Go project not found at $PROJECT_DIR (missing go.mod). Run steps/03-scaffold-go-project/apply.sh first (or set --dir)."
  fi
}

require_operator_project() {
  if [[ ! -f "$PROJECT_DIR/PROJECT" ]]; then
    fail "Kubebuilder project not found at $PROJECT_DIR (missing PROJECT file). Run steps/16-promote-to-operator/apply.sh first (or set --dir)."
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

kubectl_ctx() {
  kubectl --context "kind-${CLUSTER_NAME}" "$@"
}

wait_for() {
  local timeout_s="$1"
  local desc="$2"
  shift 2
  local deadline=$((SECONDS + timeout_s))

  info "Waiting (up to ${timeout_s}s) for: $desc"
  while true; do
    if "$@" >/dev/null 2>&1; then
      pass "$desc"
      return 0
    fi
    if (( SECONDS >= deadline )); then
      fail "Timed out after ${timeout_s}s waiting for: $desc"
    fi
    sleep 2
  done
}

_healthz_ready() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsS http://127.0.0.1:8081/healthz >/dev/null 2>&1
  else
    (exec 3<>/dev/tcp/127.0.0.1/8081) 2>/dev/null
  fi
}

stop_local_manager() {
  if [[ -n "${LOCAL_MANAGER_PID:-}" ]]; then
    if kill -0 "$LOCAL_MANAGER_PID" 2>/dev/null; then
      info "Stopping local manager (PID $LOCAL_MANAGER_PID)"
      kill "$LOCAL_MANAGER_PID" 2>/dev/null || true
      wait "$LOCAL_MANAGER_PID" 2>/dev/null || true
    fi
    LOCAL_MANAGER_PID=""
  fi
  if [[ -n "${LOCAL_KUBECONFIG:-}" && -f "$LOCAL_KUBECONFIG" ]]; then
    rm -f "$LOCAL_KUBECONFIG"
    LOCAL_KUBECONFIG=""
  fi
}

stop_keycloak_port_forward() {
  if [[ -n "${KC_PF_PID:-}" ]]; then
    if kill -0 "$KC_PF_PID" 2>/dev/null; then
      info "Stopping Keycloak port-forward (PID $KC_PF_PID)"
      kill "$KC_PF_PID" 2>/dev/null || true
      wait "$KC_PF_PID" 2>/dev/null || true
    fi
    KC_PF_PID=""
  fi
}

_cleanup_bg_processes() {
  stop_local_manager
  stop_keycloak_port_forward
}

start_local_manager() {
  assert_file_exists "$PROJECT_DIR/bin/manager"

  if pgrep -f "$PROJECT_DIR/bin/manager" >/dev/null 2>&1; then
    fail "A local bin/manager process is already running. Stop it before running this test."
  fi

  LOCAL_KUBECONFIG="$(mktemp /tmp/auth-broker-kubeconfig.XXXXXX)"
  kind get kubeconfig --name "$CLUSTER_NAME" > "$LOCAL_KUBECONFIG"

  info "Starting local manager ($PROJECT_DIR/bin/manager), logs -> $LOCAL_MANAGER_LOG"
  KUBECONFIG="$LOCAL_KUBECONFIG" "$PROJECT_DIR/bin/manager" >"$LOCAL_MANAGER_LOG" 2>&1 &
  LOCAL_MANAGER_PID=$!
  trap _cleanup_bg_processes EXIT

  local deadline=$((SECONDS + 15))
  while true; do
    if ! kill -0 "$LOCAL_MANAGER_PID" 2>/dev/null; then
      warn "Local manager exited unexpectedly. Last log lines:"
      tail -n 30 "$LOCAL_MANAGER_LOG" >&2 || true
      fail "Local manager failed to start"
    fi
    if _healthz_ready; then
      pass "Local manager is ready on :8081/healthz (PID $LOCAL_MANAGER_PID)"
      return 0
    fi
    if (( SECONDS >= deadline )); then
      warn "Local manager healthz check timed out. Last log lines:"
      tail -n 30 "$LOCAL_MANAGER_LOG" >&2 || true
      fail "Timed out waiting for local manager :8081/healthz"
    fi
    sleep 1
  done
}

start_keycloak_port_forward() {
  local local_port="${1:-$KC_PF_PORT}"
  KC_PF_PORT="$local_port"

  info "Port-forwarding svc/keycloak in $IDP_NS to 127.0.0.1:${KC_PF_PORT}"
  kubectl_ctx port-forward -n "$IDP_NS" svc/keycloak "${KC_PF_PORT}:8080" >"$KC_PF_LOG" 2>&1 &
  KC_PF_PID=$!
  trap _cleanup_bg_processes EXIT

  local deadline=$((SECONDS + 20))
  while true; do
    if ! kill -0 "$KC_PF_PID" 2>/dev/null; then
      warn "Keycloak port-forward exited unexpectedly. Last log lines:"
      tail -n 20 "$KC_PF_LOG" >&2 || true
      fail "Keycloak port-forward failed"
    fi
    if curl -fsS "http://127.0.0.1:${KC_PF_PORT}/realms/master/.well-known/openid-configuration" >/dev/null 2>&1; then
      pass "Keycloak reachable via port-forward at http://127.0.0.1:${KC_PF_PORT}"
      return 0
    fi
    if (( SECONDS >= deadline )); then
      fail "Timed out waiting for Keycloak port-forward at http://127.0.0.1:${KC_PF_PORT}"
    fi
    sleep 1
  done
}
