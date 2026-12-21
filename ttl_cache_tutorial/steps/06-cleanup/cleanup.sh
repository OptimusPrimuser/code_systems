#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

SCRIPT_EXTRA_USAGE="  --keep-project             Keep the generated project directory (default)
  --purge                    Also delete the project directory and .tutorial.env"
parse_common_args "$@"
set -- "${REMAINING_ARGS[@]+"${REMAINING_ARGS[@]}"}"

KEEP_PROJECT=1
PURGE=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --keep-project)
      KEEP_PROJECT=1
      PURGE=0
      shift
      ;;
    --purge)
      PURGE=1
      KEEP_PROJECT=0
      shift
      ;;
    *)
      fail "Unknown argument: $1 (supported: --keep-project, --purge)"
      ;;
  esac
done

step_header "Step 06: Cleaning Up Generated Tutorial Files"

if [[ "$PURGE" -eq 1 && "$KEEP_PROJECT" -eq 0 ]]; then
  if [[ -d "$PROJECT_DIR" ]]; then
    if [[ -f "$PROJECT_DIR/go.mod" && -f "$PROJECT_DIR/cache.go" && "$PROJECT_DIR" != "/" && "$PROJECT_DIR" != "$HOME" && "$PROJECT_DIR" != "$TUTORIAL_ROOT" ]]; then
      info "Removing generated project directory (--purge): $PROJECT_DIR"
      rm -rf "$PROJECT_DIR"
    else
      fail "Refusing to remove $PROJECT_DIR (missing go.mod/cache.go marker or unsafe target path)"
    fi
  else
    info "Project directory does not exist at $PROJECT_DIR; nothing to remove."
  fi
  rm -f "$TUTORIAL_CONFIG"
  info "Removed saved tutorial configuration ($TUTORIAL_CONFIG)"
else
  info "Keeping generated project directory at $PROJECT_DIR (pass --purge to delete it)"
fi

pass "Cleanup completed"
