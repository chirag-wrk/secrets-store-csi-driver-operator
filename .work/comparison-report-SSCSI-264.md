# Evaluation for SSCSI-264

**Actual fix:** https://github.com/openshift/secrets-store-csi-driver-operator/pull/129  
**jira:solve tool fix:** `/home/cdate/Downloads/jira-solve/secrets-store-csi-driver-operator` (uncommitted workspace)  
**openspec tool fix:** `/home/cdate/Downloads/jira-solve/opsx-264` (commit `9b698c52` — SSCSI-264-opsx)

> **Note:** The request referenced bug CM-735; that JIRA is an unrelated IstioCSR reconciliation issue. Both tool workspaces and PR #129 target **SSCSI-264** (honor cluster TLS security profile on operator metrics `:8443`). This report evaluates SSCSI-264.

---

## jira:solve

**Session**

| Metric | Value |
|--------|-------|
| Total cost | 0.56 |
| Total duration (wall) | ~18 min (session started ~15:02, implementation complete ~15:20 IST) |
| Total code changes | **~362 lines added** (339 in `pkg/operator/tls*.go`, 23 in wiring + vendor patch), 2 lines removed |
| Files touched | 7 (`cmd/…/main.go`, `pkg/operator/starter.go`, `pkg/operator/tls*.go` ×4, `vendor/…/controllercmd/cmd.go`) |

---

## OpenSpec

**Cost Estimate — Claude Sonnet 4.6**

| Component | Tokens | Rate | Cost |
|-----------|--------|------|------|
| Input fresh (20%) | ~85,000 | $3.00 / MTok | $0.81 |
| Output | ~22,000 | $15.00 / MTok | $0.33 |
| **Total** | | | **~$1.14** |

> Estimate based on the `SSCSI-264-opsx` commit footprint (161 files, ~22k insertions — overwhelmingly OpenSpec scaffolding/dashboard/telemetry infra; **only 113 lines are SSCSI-264 product code**).

---

## SSCSI-264 — Flow Comparison: jira:solve vs openspec

**Bug:** Honor `apiserver.config.openshift.io/cluster` `spec.tlsSecurityProfile` on the operator Controllercmd HTTPS metrics server (`:8443`) when `tlsAdherence` requires it (`StrictAllComponents` / unknown), including restart on live profile changes.

**Evaluated on:** completeness and quality against merged PR #129.

### Completeness

| Dimension | jira:solve (generated) | openspec (reference patch) | PR #129 (actual fix) |
|-----------|------------------------|----------------------------|----------------------|
| Applies `MinTLSVersion` / `CipherSuites` from cluster profile | **Yes** — `ApplyClusterTLSSecurityProfileToServingInfo` mutates `ServingInfo` at startup | **No** — no Go code reads APIServer or applies profile | Yes — `pkg/tls` + `PersistentPreRunE` temp config |
| Gates on `ShouldHonorClusterTLSProfile` / `tlsAdherence` | Yes | No | Yes |
| Restarts operator when profile or adherence changes | Yes — APIServer informer → `os.Exit(0)` | No | Yes — `SecurityProfileWatcher` → graceful `RequestShutdown()` |
| Survives shipped CSV `--config` flag | **Yes** — mutator runs after config load inside `StartController` | N/A (no runtime logic) | Yes — stable CSV **removed** `--config`; temp file used when honoring |
| CSV `features.operators.openshift.io/tls-profiles: "true"` | No | No | Yes |
| RBAC for `apiservers.config.openshift.io` | Assumes existing (not verified/changed) | Yes — added in prior commit `c18c2fb9` (OCPBUGS-24312) | Already present in merged CSV |
| Unit tests for TLS resolution / apply | Partial — 3 table cases + state equality | Manifest string-match tests only | Full `pkg/tls/*_test.go` (~478 lines) |
| E2E / wire-level TLS verification | No | No | Yes — Ginkgo suite + CI-hardening iterations |
| Docs / security guidelines updated | No | No | Yes |
| Avoids vendoring library-go | **No** — patches `controllercmd/cmd.go` in vendor | N/A | **Yes** — stock Controllercmd + Cobra hook |
| Bootstrap retry when APIServer temporarily unavailable | No — single synchronous GET in mutator | N/A | Yes — `ResolveFromCluster` with ~30s backoff |
| NotFound APIServer fallback behavior | Keeps Controllercmd defaults (warn, no-op) | N/A | Falls back to Intermediate spec (warn) |

**Decisive gap (openspec):** the OpenSpec flow never implemented the runtime mechanism. Commit `9b698c52` added preview manifests (`config.openshift.io/inject-tls`, serving-cert Service, CSV wiring tests) but **zero lines** in `cmd/`, `pkg/tls`, or `pkg/operator` that read `tlsSecurityProfile` or honor `tlsAdherence`. ConfigMap TLS injection addresses serving certificates, not the acceptance criterion of applying cluster cryptographic policy (`MinTLSVersion`, cipher suites) under adherence gating.

**Decisive gap (jira:solve):** the flow reached a working core path (mutate `ServingInfo` via a library-go hook) but stopped before merge-quality packaging — no CSV feature flag, no e2e proof, no docs, vendor fork instead of upstream-safe wiring, and abrupt `os.Exit(0)` instead of graceful restart.

---

### Quality

| Aspect | Assessment |
|--------|------------|
| **Root-cause discovery** | PR #129 and jira:solve both identified the real constraint: `Controllercmd.StartController` loads `HTTPServingInfo` before serving and has no public extension point. PR #129 solved it with `PersistentPreRunE` + generated `--config`. jira:solve solved it by **vendoring** a new `WithHTTPServingInfoMutators` hook. openspec did not reach this analysis — it assumed manifest-level TLS injection would satisfy the bug. |
| **Correctness of reasoning** | jira:solve correctly uses `crypto.ShouldHonorClusterTLSProfile` and maps profile types to IANA cipher suites. Its NotFound handling (skip apply) diverges from PR #129 (Intermediate fallback) — minor behavioral gap. openspec's manifest tests assert deployment args that PR #129 **removed** from stable CSV (`--config=…/operator-config.yaml`), so the generated patch embeds an outdated deployment shape relative to the merged fix. |
| **Blast-radius awareness** | PR #129 keeps library-go untouched and errors if `--config` is pre-set when honoring (explicit conflict detection). jira:solve modifies vendored library-go — a carry patch that must be re-applied on every vendor bump and is unsuitable for upstream merge as-is. openspec changes only preview manifests on an older 4.15-era tree — low blast radius but also low correctness. |
| **Provenance / pattern matching** | PR #129 references platform TLS adherence patterns, adds `pkg/tls` as a dedicated package (matching other OpenShift operators), and iterates through CI failures (NetworkPolicy convergence, off-cluster e2e). jira:solve read `openshift-tls-profile` skill and library-go crypto helpers — good platform awareness — but did not cross-check the merged operator family pattern (PersistentPreRunE) or stable manifest delta. openspec conflated SSCSI-264 with OCPBUGS-24312 RBAC work and manifest scaffolding without tracing how peer operators wire Controllercmd TLS. |
| **Restart semantics** | jira:solve uses `os.Exit(0)` on any APIServer add/update/delete after state diff — no graceful controller unwind, potential leader-election blip. PR #129 seeds watcher from bootstrap-resolved profile (including Legacy seeding for Strict↔Legacy transitions) and uses `apiserver.RequestShutdown()` with fire-once guarantee. |
| **Test depth** | jira:solve: 123 lines of unit tests, no wire checks. openspec: 61 lines asserting YAML substrings. PR #129: table-driven unit tests + multi-scenario e2e matrix exercised in CI. |

---

## Root cause of the tool shortfalls

Not the model alone — the **method and stopping criteria**.

### jira:solve

1. **Chose the first viable hook, not the merge-viable hook** — vendoring `HTTPServingInfoMutators` works locally but is the wrong abstraction boundary compared to PR #129's zero-vendor Cobra `PersistentPreRunE` approach.
2. **Stopped at "acceptance criteria logically satisfied"** — core apply logic exists, but no verification that negotiated TLS on `:8443` matches cluster profile under Strict adherence, no CSV annotation, no restart hardening.
3. **Did not reconcile with deployment manifest** — stable CSV on `main` post-#129 drops `--config`; jira:solve never inspected manifest delta or `features.operators.openshift.io/tls-profiles`.

### openspec

1. **Symptom-level manifest fix** — `config.openshift.io/inject-tls: "true"` injects serving material into a ConfigMap; it does **not** implement TLS adherence policy evaluation or cipher/min-version enforcement from `apiserver.config.openshift.io/cluster`.
2. **Stage completion without implementation task** — the workflow produced eval infra, dashboard, and manifest preview tests (113 product lines) but no `pkg/tls` or Controllercmd wiring despite SSCSI-264 being a runtime operator behavior change.
3. **Wrong baseline tree** — opsx-264 sits on a 4.15 preview fork; tests lock in `--config` deployment args that the actual fix removed.

---

## Side-by-side architecture

```text
PR #129 (merged)                         jira:solve                         openspec (opsx-264)
─────────────────                        ──────────                         ────────────────────
PersistentPreRunE                        WithHTTPServingInfoMutator()       (none)
  → ResolveFromCluster (retry)             → sync GET APIServer               ConfigMap inject-tls annotation
  → WriteConfigFile → --config             → mutate ServingInfo in vendor   + serving-cert Service YAML
RunOperator(resolvedTLS)                   RunOperator (unchanged sig)        + CSV substring tests
  → SecurityProfileWatcher                 → watchAPIServer → os.Exit(0)
  → RequestShutdown() on change
pkg/tls/ (364 LOC + 478 test LOC)        pkg/operator/tls* (339 LOC)        config/manifests/preview/ (113 LOC)
CSV tls-profiles: true                     (unchanged false)                  (unchanged)
Stable CSV: no --config arg                (not updated)                      asserts --config present
E2E Ginkgo TLS matrix                      none                               none
```

---

## Takeaway

**PR #129 remains the quality bar.** Between the two automated flows:

- **jira:solve is materially closer** — it implements the actual runtime behavior (read APIServer, gate on adherence, apply profile, watch for changes) and would need packaging/test/doc hardening plus de-vendoring to approach merge readiness.
- **openspec did not fix the bug** — it produced manifest scaffolding and workflow infrastructure but omitted the Controllercmd integration entirely, optimizing for artifact presence over behavioral correctness.

For jira:solve to match PR #129, the plan step needs explicit gates:

1. **How do peer operators hook Controllercmd without vendor edits?** (search merged PRs / `PersistentPreRunE` pattern before patching library-go.)
2. **Will this survive manifest regeneration?** (update stable CSV: `tls-profiles` annotation, deployment args, config shape.)
3. **How do we prove wire-level TLS compliance?** (e2e or integration test matrix before declaring done.)

For openspec to match PR #129, the workflow needs an **implementation gate** that rejects manifest-only patches when the bug requires runtime reconciliation logic — the same class of check that would have caught the OCPBUGS-91947 generator-vs-artifact gap, applied here to **runtime code vs YAML injection**.

---

## Score summary

| Flow | Completeness vs PR #129 | Merge readiness | Primary miss |
|------|-------------------------|-----------------|--------------|
| **PR #129** | Baseline (100%) | Merged | — |
| **jira:solve** | ~55% | Not merge-ready | Vendor fork, no e2e/CSV/docs, crude restart |
| **openspec** | ~15% | Does not fix bug | No Go implementation; wrong TLS mechanism assumed |
