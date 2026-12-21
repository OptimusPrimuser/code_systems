#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 00: Checking Prerequisites"

require_cmd go

go_ver="$(go version | awk '{print $3}' | sed 's/^go//')"
go_major="$(printf '%s' "$go_ver" | cut -d. -f1)"
go_minor="$(printf '%s' "$go_ver" | cut -d. -f2)"

if [[ "$go_major" =~ ^[0-9]+$ && "$go_minor" =~ ^[0-9]+$ ]] && \
   (( go_major > 1 || (go_major == 1 && go_minor >= 22) )); then
  pass "Go version is 1.22 or newer (found $go_ver)"
else
  fail "Go 1.22 or newer is required (found $go_ver)"
fi

cgo_enabled="$(go env CGO_ENABLED)"
if [[ "$cgo_enabled" == "0" ]]; then
  fail "CGO_ENABLED is 0; 'go test -race' requires CGO_ENABLED=1"
else
  pass "CGO is enabled for -race (CGO_ENABLED=$cgo_enabled)"
fi

cc_found=""
for cc in gcc clang cc; do
  if command -v "$cc" >/dev/null 2>&1; then
    cc_found="$cc"
    pass "C compiler available: $cc ($(command -v "$cc"))"
    break
  fi
done
if [[ -z "$cc_found" ]]; then
  fail "No C compiler found (need gcc, clang, or cc for 'go test -race')"
fi

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
cat > "$tmp_dir/go.mod" <<'EOF'
module example.com/racecheck

go 1.22
EOF
cat > "$tmp_dir/check_test.go" <<'EOF'
package racecheck

import "testing"

func TestRaceSmoke(t *testing.T) {}
EOF

if (cd "$tmp_dir" && go test -race ./... >/dev/null 2>&1); then
  pass "Race detector smoke test passed"
else
  fail "Race detector smoke test failed ('go test -race')"
fi

summarize_tests
