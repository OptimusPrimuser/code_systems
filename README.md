# code_systems

Hands-on systems and infrastructure tutorials.

## Tutorials

- [Kubernetes Operator Tutorial (Go + Kubebuilder)](operator_tutorial/README.md) — Step-by-step guide with automated test scripts for building, testing, and deploying a Kubernetes operator.
- [OIDC, SAML & OAuth2 Auth Broker Tutorial (Go CLI -> Kubernetes Operator)](auth_broker_tutorial/README.md) (Validating) — Build a unified OAuth2, OIDC, and SAML 2.0 client broker in Go, test it against local Keycloak, and translate it into a Kubebuilder operator (prerequisite: Kubernetes Operator Tutorial).
- [Thread-Safe TTL Cache + Singleflight Tutorial (Go)](ttl_cache_tutorial/README.md) — Step-by-step Go concurrency tutorial with `-race` verification for building an in-memory TTL cache with background cleanup, singleflight stampede protection, caller-cancel isolation, and panic recovery.

## Authoring New Tutorials

- [Tutorial Authoring & Handover Guide](TUTORIAL_GUIDE.md) — Conventions for folder layout, guidance-first teaching style, Mermaid diagrams, CLI flags, Podman/Docker support, and verification checks.
