#!/usr/bin/env bash
# Runs all tutorial steps in order: apply.sh / cleanup.sh (if present) then test.sh.
# Stops at the first failure. Supports --from NN, --only NN, and all common flags.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=common/lib.sh
source "$SCRIPT_DIR/common/lib.sh"

SCRIPT_EXTRA_USAGE="  --from NN                  Start running from step NN (e.g. --from 04)
  --only NN                  Run only step NN (e.g. --only 07)"
parse_common_args "$@"
set -- "${REMAINING_ARGS[@]+"${REMAINING_ARGS[@]}"}"

FROM_STEP="00"
ONLY_STEP=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --from)
      [[ $# -ge 2 ]] || fail "--from requires a 2-digit step number (e.g. 04)"
      FROM_STEP="$2"
      shift 2
      ;;
    --only)
      [[ $# -ge 2 ]] || fail "--only requires a 2-digit step number (e.g. 07)"
      ONLY_STEP="$2"
      shift 2
      ;;
    *)
      fail "Unknown argument: $1 (see --help)"
      ;;
  esac
done

FWD=()
[[ -n "$_FLAG_PROJECT_DIR" ]]    && FWD+=(--dir "$_FLAG_PROJECT_DIR")
[[ -n "$_FLAG_PROJECT_NAME" ]]   && FWD+=(--name "$_FLAG_PROJECT_NAME")
[[ -n "$_FLAG_REPO" ]]           && FWD+=(--repo "$_FLAG_REPO")
[[ -n "$_FLAG_CLUSTER_NAME" ]]   && FWD+=(--cluster "$_FLAG_CLUSTER_NAME")
[[ -n "$_FLAG_IMG" ]]            && FWD+=(--img "$_FLAG_IMG")
[[ -n "$_FLAG_CONTAINER_TOOL" ]] && FWD+=(--container-tool "$_FLAG_CONTAINER_TOOL")

mapfile -t step_dirs < <(find "$TUTORIAL_ROOT/steps" -mindepth 1 -maxdepth 1 -type d | sort)

if [[ ${#step_dirs[@]} -eq 0 ]]; then
  fail "No step directories found under $TUTORIAL_ROOT/steps"
fi

ran_any=0
for step_dir in "${step_dirs[@]}"; do
  step_name="$(basename "$step_dir")"
  step_num="${step_name%%-*}"

  if [[ -n "$ONLY_STEP" ]]; then
    if [[ "$step_num" != "$ONLY_STEP" ]]; then
      continue
    fi
  elif [[ "$step_num" < "$FROM_STEP" ]]; then
    continue
  fi

  ran_any=1
  step_header "Running $step_name"

  if [[ -x "$step_dir/apply.sh" ]]; then
    info "Running $step_name/apply.sh"
    "$step_dir/apply.sh" "${FWD[@]+"${FWD[@]}"}"
  fi

  if [[ -x "$step_dir/cleanup.sh" ]]; then
    info "Running $step_name/cleanup.sh"
    "$step_dir/cleanup.sh" "${FWD[@]+"${FWD[@]}"}"
  fi

  if [[ -x "$step_dir/test.sh" ]]; then
    info "Running $step_name/test.sh"
    "$step_dir/test.sh" "${FWD[@]+"${FWD[@]}"}"
  else
    fail "Missing executable test.sh in $step_dir"
  fi
done

if [[ "$ran_any" -eq 0 ]]; then
  fail "No steps matched filter (FROM_STEP=$FROM_STEP, ONLY_STEP=$ONLY_STEP)"
fi

step_header "All requested steps completed successfully!"
