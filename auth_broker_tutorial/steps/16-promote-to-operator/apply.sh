#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 16: Promoting Go Project to Kubebuilder v4 Operator"

require_go_project

if [[ -f "$PROJECT_DIR/PROJECT" ]]; then
  info "PROJECT file already exists at $PROJECT_DIR/PROJECT; skipping Kubebuilder merge."
else
  tmp_kb="$(mktemp -d /tmp/auth-broker-kb.XXXXXX)"
  trap 'rm -rf "$tmp_kb"' EXIT

  info "Scaffolding Kubebuilder v4 (identity.example.com/v1alpha1) in staging dir"
  (
    cd "$tmp_kb"
    kubebuilder init --domain example.com --repo "$REPO" --project-name "$PROJECT_NAME" --skip-go-version-check
    kubebuilder create api --group identity --version v1alpha1 --kind IdentityProvider --resource --controller --make=false
    kubebuilder create api --group identity --version v1alpha1 --kind AuthClient --resource --controller --make=false
  )

  info "Merging Kubebuilder scaffold into $PROJECT_DIR (preserving pkg/ and cmd/authbroker/)"
  for item in PROJECT Makefile Dockerfile .dockerignore .golangci.yml api config hack internal test go.mod go.sum; do
    if [[ -e "$tmp_kb/$item" ]]; then
      cp -a "$tmp_kb/$item" "$PROJECT_DIR/"
    fi
  done
  mkdir -p "$PROJECT_DIR/cmd"
  cp -a "$tmp_kb/cmd/main.go" "$PROJECT_DIR/cmd/main.go"

  # Older Kubebuilder Dockerfiles copy individual directories; ensure pkg/ is included if so.
  if grep -Fq 'COPY internal/ internal/' "$PROJECT_DIR/Dockerfile" && ! grep -Fq 'COPY pkg/ pkg/' "$PROJECT_DIR/Dockerfile"; then
    sed -i 's|COPY internal/ internal/|COPY internal/ internal/\nCOPY pkg/ pkg/|' "$PROJECT_DIR/Dockerfile"
  fi

  info "Running 'go mod tidy' in $PROJECT_DIR"
  (cd "$PROJECT_DIR" && go mod tidy)
fi

pass "Project promoted to Kubebuilder v4 operator at $PROJECT_DIR"
