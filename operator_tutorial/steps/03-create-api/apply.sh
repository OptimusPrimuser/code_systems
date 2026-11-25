#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 03: Creating App API and Controller Stub"

require_project

if [[ -f "$PROJECT_DIR/api/v1alpha1/app_types.go" ]]; then
  info "api/v1alpha1/app_types.go already exists; skipping kubebuilder create api."
else
  info "Running kubebuilder create api for webapp/v1alpha1 App"
  (
    cd "$PROJECT_DIR"
    kubebuilder create api --group webapp --version v1alpha1 --kind App --resource --controller
  )
fi

pass "App API and controller stub are present"
