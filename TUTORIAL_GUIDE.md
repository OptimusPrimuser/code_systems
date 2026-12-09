# Tutorial Authoring & Handover Guide

Conventions, writing rules, scripting architecture, and verification checks for creating new hands-on tutorials in `code_systems`. Use [`operator_tutorial/`](operator_tutorial/README.md) as the reference implementation.

---

## 1. Repository & Folder Layout

`code_systems` is a **single Git repository**—never run `git init` inside an individual tutorial folder.

Create each new tutorial under `<topic>_tutorial/`:

```text
code_systems/
├── .gitignore                 # Root ignore file (ignores generated project dirs and .tutorial.env)
├── README.md                  # Lists every tutorial + links to this guide
├── TUTORIAL_GUIDE.md          # This handover guide
└── <topic>_tutorial/
    ├── README.md              # Overview, main Mermaid + ASCII diagram, defaults table, step table, troubleshooting
    ├── run-all.sh             # Runs steps in order (--from NN, --only NN, forwards common CLI flags)
    ├── common/
    │   ├── lib.sh             # Config resolution, CLI parser, assertions, wait_for, background process helpers
    │   └── e2e.sh             # Shared end-to-end checks reused across multiple steps (optional)
    ├── solution/              # Optional spoiler reference + YAML/data fixtures used by test.sh
    └── steps/
        ├── 00-prerequisites/  # README.md + test.sh
        ├── 01-.../            # Setup/infra steps: README.md + apply.sh + test.sh
        ├── 04-.../            # Coding steps: README.md + test.sh ONLY (no apply.sh)
        └── NN-cleanup/        # README.md + cleanup.sh + test.sh
```

When adding a new tutorial:
- Add its entry to the root [README.md](README.md).
- Add its generated project directory and `<topic>_tutorial/.tutorial.env` to the root [.gitignore](.gitignore).

---

## 2. Teaching & Writing Rules

### Guidance Over Outright Code
- **Coding steps must NOT include `apply.sh`** that copies finished code into the learner's project. Only infrastructure, scaffolding, install, deploy, and cleanup steps get `apply.sh` / `cleanup.sh`.
- **Keep `solution/` as an optional spoiler**: Link to it quietly at the bottom of the step (`> **Stuck?** Check the optional spoiler in ...`). Keep test fixtures (for example valid/invalid YAML samples) in `solution/` so `test.sh` can use them.
- **Make `test.sh` genuinely verify coding steps**: Assert key symbols/patterns (like `Deployment` and `Service` in [`steps/07-unit-tests-envtest/test.sh`](operator_tutorial/steps/07-unit-tests-envtest/test.sh)) so untouched scaffold stubs cannot pass trivially.

### Plain Language & Zero-Prior-Knowledge Flow
- **Short sentences, active voice, everyday analogies**: Explain terms before using them—for example, `.spec` vs `.status` as a restaurant order ticket (customer order vs. kitchen update), or `OwnerReferences` as a *"Property of this App"* tag.
- **Logical reading order**: Introduce every concept **before** showing a diagram, table, or checklist that uses it. Put explanations and diagrams/examples right next to each other instead of dumping all prose first and all visuals at the end.
- **Numbered subsections for multi-concept steps**: Break complex `## Key Ideas` into `### 1. ...`, `### 2. ...` (see [`steps/04-define-crd-types/README.md`](operator_tutorial/steps/04-define-crd-types/README.md) and [`steps/06-implement-reconciler/README.md`](operator_tutorial/steps/06-implement-reconciler/README.md)).
- **Avoid redundant sections**: Fold practical reminders straight into `## Your Task` rather than duplicating `## Key Ideas` in a separate `## Hints` section.
- **Use unrelated toy examples for syntax**: Teach syntax with made-up types/fields (such as `TimeoutSeconds`, `widget` + `ConfigMap`, or `BankAccount`) so learners see the exact pattern without spoiling the exercise.
- **Do not compare to other programming languages** (no Jest/Mocha/Java/Python analogies) unless the user asks.
- **Split deep language/library fundamentals into separate Markdown files**: Keep step READMEs focused on the domain; put standalone fundamentals in a sibling doc with bidirectional links (for example [`steps/07-unit-tests-envtest/GINKGO_GOMEGA.md`](operator_tutorial/steps/07-unit-tests-envtest/GINKGO_GOMEGA.md), kept pure Go with zero Kubernetes terms).
- **Single source of truth**: Never duplicate config defaults or validation defaults across two layers in reference code or instructions; rely on the primary definition and fail loudly on unexpected `nil`/missing values.

---

## 3. Flowchart & Mermaid Conventions

- Add Mermaid diagrams (`graph LR` preferred for horizontal reading; `graph TD` when vertical branching is clearer) inside concept sections.
- **Strict Mermaid compatibility rules** (many Markdown previewers choke on these):
  - **No double quotes (`"`)** inside node or edge labels.
  - **No parentheses (`(` `)`)** inside node or edge labels.
  - **No HTML-style angle brackets (`<word>`)** inside node or edge labels (keep arrow syntax like `-->` and `<-->`).
  - Use simple alphanumeric node IDs (`API`, `Dep`, `Svc`) and simple shapes (`[label]`, `{decision}`).
- In the tutorial's top-level `README.md`, include a plain-text ASCII fallback right below the main Mermaid diagram for viewers without Mermaid support.

---

## 4. Bash Scripting, Config & CLI Architecture

### Script Boilerplate
Every script must work from **any** current working directory:
- Start with `#!/usr/bin/env bash` and `set -euo pipefail`.
- Resolve `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"` and source `common/lib.sh` with a `# shellcheck source=...` directive.
- Run `make` or build commands inside a subshell: `(cd "$PROJECT_DIR" && make build)`.
- Quote all file and directory variables (`"$PROJECT_DIR"`)—user paths may contain spaces.

### Uniform CLI Flags & Config Precedence
Every `apply.sh`, `test.sh`, `cleanup.sh`, and `run-all.sh` should accept the same common flags via `parse_common_args` / `parse_common_args_strict` in [`common/lib.sh`](operator_tutorial/common/lib.sh):

| Flag | Purpose |
| --- | --- |
| `--dir PATH` | Target project directory (normalize relative paths via `_abs_path`, without `mkdir`) |
| `--name NAME` | Project name (validate DNS-1123 or tool constraints before creating directories) |
| `--repo MODULE` | Module/package path |
| `--cluster NAME` | Local cluster name (if applicable) |
| `--img IMAGE` | Container image tag (if applicable) |
| `--container-tool TOOL` | `docker` or `podman` (if applicable) |
| `-h`, `--help` | Combined script-specific + common help |

**Precedence:** `CLI flag > environment variable > .tutorial.env > default`

### Scaffolding Step (`02-scaffold-project`)
- Prompt interactively **only** when `[[ -t 0 ]]` and the flag was omitted (always use `read ... || true` under `set -e`).
- When non-interactive, silently accept flags/env/defaults so CI and automated runs never hang.
- Validate `--name` and `--repo` **before** `mkdir` or running scaffolding tools.
- Persist chosen settings with `printf '%q\n'` into `<topic>_tutorial/.tutorial.env` so later steps automatically target the user's project.

### Critical Bash Pitfalls to Avoid
1. **Do NOT `export` project-derived variables in `common/lib.sh`**: Variables like `PROJECT_DIR`, `PROJECT_NAME`, `REPO`, `IMG`, `OPERATOR_NS`, and `MANAGER_DEPLOY` must stay unexported. If exported, `run-all.sh` passes stale initial defaults down to later steps and overrides what Step 02 wrote to `.tutorial.env`. Instead, `run-all.sh` forwards only explicit user-supplied CLI flags in `FWD=()`.
2. **Empty array expansion under `set -u`**: Always expand optional arrays as `"${ARR[@]+"${ARR[@]}"}"`.
3. **Background processes**: Never start background services with `make run` or `go run`—killing `make` leaves child processes orphaned. Compile the binary first, launch it directly, wait on its health endpoint, and kill it in a `trap stop_... EXIT`.
4. **Safe `--purge` in `cleanup.sh`**: Only run `rm -rf "$PROJECT_DIR"` when `--purge` is passed **and** a known project marker file exists inside `"$PROJECT_DIR"` **and** the path is not `/`, `$HOME`, or `$TUTORIAL_ROOT` (see [`steps/11-cleanup/cleanup.sh`](operator_tutorial/steps/11-cleanup/cleanup.sh)).

---

## 5. Docker & Podman Support (Container / Kubernetes Tutorials)

- **Auto-detection**: Prefer real `docker` (`command -v docker` and `! docker --version 2>/dev/null | grep -qi podman`), otherwise fall back to `podman`. Never run `docker info` during `lib.sh` sourcing (slow and breaks when daemon is stopped).
- **Podman behavior to wire into scripts automatically**:
  - Export `KIND_EXPERIMENTAL_PROVIDER=podman` when `CONTAINER_TOOL=podman`.
  - Default local image tags to `localhost/<name>:v0.1.0` (without `localhost/`, Kubernetes attempts to pull from `docker.io/library/...` and fails with `ErrImagePull`).
  - Pass `CONTAINER_TOOL="$CONTAINER_TOOL"` to `make docker-build`.
  - Load images into `kind` via `podman save -o "$archive_dir/image.tar" "$IMG"` + `kind load image-archive` (cleaning `archive_dir` with `trap`), rather than `kind load docker-image` (see [`steps/10-deploy-in-cluster/apply.sh`](operator_tutorial/steps/10-deploy-in-cluster/apply.sh)).
- **Podman gotchas to document in prerequisites / deploy / troubleshooting**:
  - **Rootless cgroup v2 delegation**: Warn in Step 00 if rootless, and document `systemd-run --user --scope --property=Delegate=yes` in cluster setup.
  - **`.dockerignore` traversal (`buildah#6417`)**: If `.dockerignore` starts with `**`, warn before `make docker-build` and document adding `!cmd`, `!api`, `!api/v1alpha1`, `!internal`, `!internal/controller` (or `!*/`) above `!**/*.go`.
  - **Don't mix `sudo` and non-`sudo` Podman**: Rootful and rootless Podman have separate image stores and kubeconfigs.

---

## 6. Reference Files & Pre-Handoff Verification

Reference files in `operator_tutorial/`:
- Orchestrator & config: [`run-all.sh`](operator_tutorial/run-all.sh), [`common/lib.sh`](operator_tutorial/common/lib.sh), [`common/e2e.sh`](operator_tutorial/common/e2e.sh)
- Interactive scaffolding: [`steps/02-scaffold-project/apply.sh`](operator_tutorial/steps/02-scaffold-project/apply.sh)
- Guidance-style step READMEs: [`steps/04-define-crd-types/README.md`](operator_tutorial/steps/04-define-crd-types/README.md), [`steps/06-implement-reconciler/README.md`](operator_tutorial/steps/06-implement-reconciler/README.md)
- Standalone fundamentals doc: [`steps/07-unit-tests-envtest/GINKGO_GOMEGA.md`](operator_tutorial/steps/07-unit-tests-envtest/GINKGO_GOMEGA.md)

Run these static checks from inside `<topic>_tutorial/` before finishing any tutorial:

```bash
# 1. Shell syntax & linting
chmod +x run-all.sh common/*.sh steps/*/*.sh
for f in run-all.sh common/*.sh steps/*/*.sh; do bash -n "$f" || echo "SYNTAX FAIL $f"; done
command -v shellcheck >/dev/null && shellcheck -x run-all.sh common/*.sh steps/*/*.sh

# 2. Go formatting (if Go tutorial)
gofmt -l solution/

# 3. Markdown fences, Mermaid strict syntax, relative links, and no leaked solution code
python3 -c '
import re, pathlib
fence = chr(96) * 3
mds = [pathlib.Path("README.md"), *sorted(pathlib.Path("steps").glob("*/*.md"))]
for md in mds:
    text = md.read_text()
    assert text.count(fence) % 2 == 0, f"{md}: unbalanced fences"
    links = re.findall(r"\]\(([^)#]+)\)", text)
    missing = [l for l in links if not l.startswith("http") and not (md.parent / l).resolve().exists()]
    assert not missing, f"{md}: missing links {missing}"
    for b in re.findall(rf"{fence}mermaid\n(.*?){fence}", text, re.S):
        assert "\"" not in b and "(" not in b and ")" not in b and not re.search(r"<[A-Za-z]", b), f"{md}: bad mermaid:\n{b}"
print(f"Verified {len(mds)} Markdown files")
'

# 4. Precedence & CLI flag smoke tests (replace var names if tutorial differs)
bash -c 'source common/lib.sh; bash -c "echo child:\${PROJECT_DIR:-unset}"'  # must print child:unset
./run-all.sh --help
```
