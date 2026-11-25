# Step 04: Define CRD Types & Validation

In this step, **you** define the fields and validation rules for `App` in `<project-dir>/api/v1alpha1/app_types.go`, update the sample YAML, and generate the CRD YAML.

## Key Ideas

### 1. How an `App` Object Is Split (`spec` vs `status`)

Think of an `App` object like a restaurant order ticket:
- **`.spec`** = What the **customer** ordered (`image`, `replicas`, `port`). Users edit this.
- **`.status`** = What the **kitchen** writes back (`availableReplicas`, `conditions`). Only your operator writes this.

Normally both halves live on the same sheet, so simultaneous edits could overwrite each other. Kubernetes fixes this by giving `.status` its own write-slot (`/status`) and `/scale` its own endpoint (`/scale`)—so `kubectl apply` only saves `.spec`, while `r.Status().Update(...)` only saves `.status`.

Kubernetes also tracks two separate counters on every object:
- **`metadata.generation`** ("spec version"): Starts at `1` and only goes up (`2`, `3`, ...) when **`.spec`** changes. Updating `.status` leaves `generation` unchanged, so controllers can tell when a user changed what they ordered.
- **`metadata.resourceVersion`** ("any-edit version"): Changes on **every** write (`.spec`, `.status`, or metadata). Kubernetes uses it internally to spot conflicting edits.

```mermaid
graph LR
  User[User kubectl apply] -->|writes /apps/name| Spec[Updates .spec and bumps generation]
  Ctrl[Controller Status.Update] -->|writes /apps/name/status| Stat[Updates .status without bumping generation]
  Scale[User kubectl scale] -->|writes /apps/name/scale| Rep[Updates .spec.replicas]
```

### 2. How You Configure Rules in Go (Kubebuilder Markers)

Go doesn't have built-in annotations like Java (`@Min(1)`) or Python decorators, so Kubebuilder uses special Go comments starting with `// +` called **markers**. Go ignores them when compiling, and `controller-gen` reads them during `make manifests` to generate Kubernetes YAML.

How to read `// +kubebuilder:validation:Minimum=1`:

```text
// +   kubebuilder : validation : Minimum=1
   |        |            |            +-- the rule (value must be >= 1)
   |        |            +-- category (validation, default, subresource, printcolumn, rbac)
   |        +-- tool name
   +-- "+" tells controller-gen: "process this comment, don't ignore it"
```

Markers used in this tutorial:

| Marker | Plain English Meaning |
| --- | --- |
| `// +kubebuilder:object:root=true` | Marks `App` and `AppList` as standalone Kubernetes objects (with `apiVersion`, `kind`, `metadata`)—unlike nested helper structs (`AppSpec`, `AppStatus`)—so `make generate` adds `DeepCopyObject()` and `make manifests` generates a CRD for `App` |
| `// +kubebuilder:subresource:status` | Turns on the separate `/status` write-slot so user `.spec` edits and controller `.status` updates don't overwrite each other |
| `// +kubebuilder:subresource:scale:specpath=...,statuspath=...` | Turns on the `/scale` endpoint and maps it to your desired (`specpath`) and current (`statuspath`) replica fields so `kubectl scale app` works |
| `// +kubebuilder:validation:Minimum=0` | Input check (`MinLength`, `Minimum`, `Maximum`) |
| `// +kubebuilder:default=1` | Value Kubernetes fills in if the user leaves it out |
| `// +kubebuilder:printcolumn:...` | Add a column to `kubectl get apps` (`Image`, `Desired`, `Available`, `Age`) |
| `// +kubebuilder:rbac:...` | Add a permission to the operator's Role YAML (Step 06) |

For example, adding markers to an unrelated `TimeoutSeconds` field in Go:

```go
// +optional
// +kubebuilder:validation:Minimum=1
// +kubebuilder:default=30
TimeoutSeconds int32 `json:"timeoutSeconds,omitempty"`
```

generates this OpenAPI rule inside the CRD YAML:

```yaml
timeoutSeconds:
  type: integer
  minimum: 1
  default: 30
```

And a print column marker above a root struct looks like:

```go
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
```

### 3. Turning Go Code into Kubernetes YAML

Once you edit `api/v1alpha1/app_types.go`, two `make` targets generate Go helper methods (`make generate`) and the CRD YAML (`make manifests`):

```mermaid
graph LR
  Types[api/v1alpha1/app_types.go structs and markers] -->|make generate| Deep[zz_generated.deepcopy.go]
  Types -->|make manifests| CRD[config/crd/bases/webapp.example.com_apps.yaml]
```

## Your Task

### 1. Edit `<project-dir>/api/v1alpha1/app_types.go`

Fill in `AppSpec`, `AppStatus`, and the markers above `App`:

**`AppSpec` fields** (put `// +optional` above optional fields so `controller-gen` doesn't require them):

| Field | Go Type | JSON Tag | Rules & Markers |
| --- | --- | --- | --- |
| `Image` | `string` | `json:"image"` | Required container image; non-empty (`+kubebuilder:validation:MinLength=1`) |
| `Replicas` | `*int32` | `json:"replicas,omitempty"` | Optional; min `0`, max `10`, default `1` |
| `Port` | `int32` | `json:"port,omitempty"` | Optional; min `1`, max `65535`, default `80` |

> **Why `*int32` for `Replicas`?** With a pointer, `nil` means "not provided" (so Kubernetes fills in the default `1`), whereas `0` means "run zero pods".

**`AppStatus` fields:**

| Field | Go Type | JSON Tag | Rules & Markers |
| --- | --- | --- | --- |
| `AvailableReplicas` | `int32` | `json:"availableReplicas,omitempty"` | Mirrors ready replicas from the owned `Deployment` |
| `Conditions` | `[]metav1.Condition` | `json:"conditions,omitempty"` | Optional map-style list keyed by `type` (`+listType=map`, `+listMapKey=type`, `+optional`) |

**Markers & fields on `App`:**
- Add these markers directly above the `App` struct:
  - `+kubebuilder:object:root=true`
  - `+kubebuilder:subresource:status`
  - `+kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.availableReplicas`
  - Four `+kubebuilder:printcolumn` markers:
    - `Image` (`type=string`, `JSONPath=.spec.image`)
    - `Desired` (`type=integer`, `JSONPath=.spec.replicas`)
    - `Available` (`type=integer`, `JSONPath=.status.availableReplicas`)
    - `Age` (`type=date`, `JSONPath=.metadata.creationTimestamp`)
- Keep `App.Spec` required (`json:"spec"`, no `omitempty`) and `App.Status` optional (`json:"status,omitempty"`).
- Leave the `init()` function at the bottom alone (`SchemeBuilder.Register(&App{}, &AppList{})`).

### 2. Update `<project-dir>/config/samples/webapp_v1alpha1_app.yaml`

Update the sample `App` (`metadata.name: app-sample`) to set:
- `image: nginx:1.27`
- `replicas: 2`
- `port: 80`

## Verification

Generate `zz_generated.deepcopy.go` and the CRD YAML, then run the check script:

```bash
cd <project-dir>
make generate manifests
cd -
./steps/04-define-crd-types/test.sh
```

### Expected Output

```text
=== Step 04: Verifying CRD Types & Generated Manifests ===
[PASS] make generate manifests succeeded
[PASS] File .../config/crd/bases/webapp.example.com_apps.yaml contains 'image:'
...
[PASS] File .../config/crd/bases/webapp.example.com_apps.yaml contains 'additionalPrinterColumns'
[PASS] make build succeeded

Summary: 12 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/app_types.go`](../../solution/app_types.go).
