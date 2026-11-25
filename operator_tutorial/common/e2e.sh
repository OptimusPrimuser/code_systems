#!/usr/bin/env bash
# Shared end-to-end test suite for the App operator (used by steps 08 and 10).
# Expects common/lib.sh to already be sourced by the caller.

_app_e2e_cleanup() {
  kubectl_ctx delete app app-sample -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null 2>&1 || true
}

_dep_exists() {
  kubectl_ctx get deployment app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

_svc_exists() {
  kubectl_ctx get service app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

_dep_gone() {
  ! kubectl_ctx get deployment app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

_svc_gone() {
  ! kubectl_ctx get service app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

_app_status_ready() {
  local avail cond
  avail="$(kubectl_ctx get app app-sample -n "$DEMO_NS" -o jsonpath='{.status.availableReplicas}' 2>/dev/null || true)"
  cond="$(kubectl_ctx get app app-sample -n "$DEMO_NS" -o jsonpath='{.status.conditions[?(@.type=="Available")].status}' 2>/dev/null || true)"
  [[ "$avail" == "2" && "$cond" == "True" ]]
}

_dep_replicas_is() {
  local expected="$1"
  local actual
  actual="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.spec.replicas}' 2>/dev/null || true)"
  [[ "$actual" == "$expected" ]]
}

_dep_image_is() {
  local expected="$1"
  local actual
  actual="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.spec.template.spec.containers[0].image}' 2>/dev/null || true)"
  [[ "$actual" == "$expected" ]]
}

run_app_e2e() {
  local sample_file="$TUTORIAL_ROOT/solution/webapp_v1alpha1_app.yaml"
  assert_file_exists "$sample_file"

  info "Ensuring demo namespace $DEMO_NS exists"
  kubectl_ctx create namespace "$DEMO_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null

  _app_e2e_cleanup

  info "Applying sample App CR in namespace $DEMO_NS"
  kubectl_ctx apply -n "$DEMO_NS" -f "$sample_file" >/dev/null
  pass "Applied App/app-sample in $DEMO_NS"

  wait_for 180 "Deployment app-sample is created" _dep_exists
  wait_for 60 "Service app-sample is created" _svc_exists

  local owner_kind owner_name
  owner_kind="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.ownerReferences[0].kind}')"
  owner_name="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.ownerReferences[0].name}')"
  assert_eq "App" "$owner_kind" "Deployment ownerReference kind is App"
  assert_eq "app-sample" "$owner_name" "Deployment ownerReference name is app-sample"

  info "Waiting for Deployment app-sample rollout to complete"
  if kubectl_ctx rollout status deployment/app-sample -n "$DEMO_NS" --timeout=180s >/dev/null; then
    pass "Deployment app-sample rolled out successfully"
  else
    fail "Deployment app-sample failed to roll out"
  fi

  wait_for 60 "App status shows availableReplicas=2 and Available=True" _app_status_ready

  info "Testing scale subresource (scaling App to 3 replicas)"
  if kubectl_ctx scale app app-sample -n "$DEMO_NS" --replicas=3 >/dev/null 2>&1; then
    pass "kubectl scale app app-sample --replicas=3 succeeded"
  else
    fail "kubectl scale app app-sample --replicas=3 failed"
  fi
  wait_for 60 "Deployment replicas updated to 3" _dep_replicas_is 3

  info "Testing spec.image update (nginx:1.27-alpine)"
  kubectl_ctx patch app app-sample -n "$DEMO_NS" --type=merge -p '{"spec":{"image":"nginx:1.27-alpine"}}' >/dev/null
  wait_for 60 "Deployment image updated to nginx:1.27-alpine" _dep_image_is "nginx:1.27-alpine"

  info "Deleting App CR and verifying Kubernetes garbage collection"
  kubectl_ctx delete app app-sample -n "$DEMO_NS" >/dev/null
  wait_for 60 "Deployment app-sample is garbage collected" _dep_gone
  wait_for 60 "Service app-sample is garbage collected" _svc_gone
}
