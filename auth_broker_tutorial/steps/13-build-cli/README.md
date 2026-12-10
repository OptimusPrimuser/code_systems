# Step 13: Build the `authbroker` CLI

In this step, **you** wire everything from Phase 1 into `<project-dir>/cmd/authbroker/main.go` using Go's standard library `flag` package—producing a clean CLI binary at `<project-dir>/bin/authbroker`.

## Key Ideas

### 1. Subcommand Routing with Standard `flag.FlagSet`

Using `flag.NewFlagSet("client create", flag.ContinueOnError)` lets each subcommand parse its own flags (`--file`, `--id`) alongside common provider flags (`--provider`, `--base-url`, `--realm`, `--username`, `--password`, `--issuer-url`, `--iat`, `--state-file`) without any external CLI library.

### 2. Registry Wiring

Register `"keycloak"`, `"dcr"`, and `"inmemory"` on a `provider.Registry`, build the requested driver from CLI flags/env vars, wrap it in `broker.NewService(p, broker.NewStateStore(stateFile))`, and print structured JSON to stdout.

## Your Task

Implement `<project-dir>/cmd/authbroker/main.go` supporting:
- `authbroker --help`
- `authbroker provider ping [flags]`
- `authbroker client create --file <spec.json> [flags]`
- `authbroker client get --id <client-id> [flags]`
- `authbroker client update --id <client-id> --file <spec.json> [flags]`
- `authbroker client delete --id <client-id> [flags]`
- `authbroker client list [flags]`

Use environment fallbacks where helpful (`AUTHBROKER_PROVIDER`, `KEYCLOAK_URL`, `KEYCLOAK_REALM`, `KEYCLOAK_ADMIN`, `KEYCLOAK_ADMIN_PASSWORD`, `OIDC_ISSUER_URL`, `KEYCLOAK_IAT`, `AUTHBROKER_STATE_FILE`).

## Verification

Build the binary and run the step check:

```bash
cd <project-dir>
go build -o bin/authbroker ./cmd/authbroker
cd -
./steps/13-build-cli/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/cmd/authbroker/main.go`](../../solution/phase1/cmd/authbroker/main.go).
