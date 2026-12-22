#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

SCRIPT_EXTRA_USAGE="  --expect-purged            Verify the project directory and .tutorial.env were removed"
parse_common_args "$@"
set -- "${REMAINING_ARGS[@]+"${REMAINING_ARGS[@]}"}"

EXPECT_PURGED=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --expect-purged)
      EXPECT_PURGED=1
      shift
      ;;
    *)
      fail "Unknown argument: $1 (supported: --expect-purged)"
      ;;
  esac
done

step_header "Step 06: Verifying Cleanup State"

if [[ "$EXPECT_PURGED" -eq 1 ]]; then
  if [[ ! -e "$PROJECT_DIR" ]]; then
    pass "Project directory removed: $PROJECT_DIR"
  else
    fail "Expected project directory to be removed, but it still exists: $PROJECT_DIR"
  fi
  if [[ ! -e "$TUTORIAL_CONFIG" ]]; then
    pass "Tutorial config removed: $TUTORIAL_CONFIG"
  else
    fail "Expected tutorial config to be removed, but it still exists: $TUTORIAL_CONFIG"
  fi
else
  if [[ -d "$PROJECT_DIR" ]]; then
    pass "Project directory kept at $PROJECT_DIR"
    assert_file_exists "$PROJECT_DIR/go.mod"
  else
    fail "Expected project directory to be kept at $PROJECT_DIR (pass --expect-purged if you ran cleanup.sh --purge)"
  fi
fi

summarize_tests
