# code_systems

Hands-on systems and infrastructure tutorials.

## Tutorials

- [Kubernetes Operator Tutorial (Go + Kubebuilder)](operator_tutorial/README.md) — Step-by-step guide with automated test scripts for building, testing, and deploying a Kubernetes operator.
- [OIDC, SAML & OAuth2 Auth Broker Tutorial (Go CLI -> Kubernetes Operator)](auth_broker_tutorial/README.md) (Validating) — Build a unified OAuth2, OIDC, and SAML 2.0 client broker in Go, test it against local Keycloak, and translate it into a Kubebuilder operator (prerequisite: Kubernetes Operator Tutorial).

### Systems Coding Challenges (Go)

- [01 — Thread-Safe TTL Cache + Singleflight](systems_coding/01_ttl_cache_singleflight/README.md) — 4-phase Go stdlib challenge with `-race` tests (lazy expiry, background cleanup, singleflight coalescing, caller-cancel isolation & panic recovery).

## Authoring New Tutorials

- [Tutorial Authoring & Handover Guide](TUTORIAL_GUIDE.md) — Conventions for folder layout, guidance-first teaching style, Mermaid diagrams, CLI flags, Podman/Docker support, and verification checks.
