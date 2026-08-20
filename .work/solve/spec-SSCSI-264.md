# SSCSI-264 Implementation Plan

## Issue Summary

Honor centrally administered cluster TLS configuration on the operator metrics HTTPS server (`0.0.0.0:8443`). The operand servers (CSI gRPC, metrics :8095, pprof :6065) do not use TLS and are out of scope.

## Acceptance Criteria

1. Operator metrics server honors `apiserver.config.openshift.io/cluster` `spec.tlsSecurityProfile` when `tlsAdherence` requires it (`StrictAllComponents` or unknown values via `ShouldHonorClusterTLSProfile`).
2. Under `LegacyAdheringComponentsOnly` / empty `tlsAdherence`, keep existing library-go Intermediate defaults (operator was not a legacy adhering component).
3. Operator restarts when cluster TLS profile or `tlsAdherence` changes so new connections use updated settings.
4. APIServer read RBAC already exists in CSV.

## Implementation Steps

1. Add `pkg/operator/tls.go` with helpers to resolve APIServer TLS profile and apply `MinTLSVersion` / `CipherSuites` to `configv1.ServingInfo`, gated by `crypto.ShouldHonorClusterTLSProfile`.
2. Extend library-go `ControllerCommandConfig` with `WithHTTPServingInfoMutators` hook applied before metrics server startup.
3. Wire mutator from `cmd/secrets-store-csi-driver-operator/main.go`.
4. Add APIServer informer watcher in `RunOperator` to exit process on TLS profile / adherence changes (pod restart picks up new settings).
5. Add unit tests in `pkg/operator/tls_test.go`.

## Out of Scope

- Operand (DaemonSet) TLS — metrics on :8095 remain plaintext per issue description.
- Commits / PR creation (per user request).
