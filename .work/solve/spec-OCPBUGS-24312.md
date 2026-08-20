# OCPBUGS-24312: Fix missing apiservers RBAC for secrets-store-csi-driver-operator

## Problem

The secrets-store-csi-driver-operator service account cannot list/watch
`apiservers.config.openshift.io`, causing reflector errors in the operator logs.

## Root Cause

The operator uses `WithCSIConfigObserverController` from library-go, which watches
`config.openshift.io/v1` APIServer resources (for TLS security profile observation).
The ClusterServiceVersion RBAC grants access to `infrastructures` and `proxies` in
`config.openshift.io`, but not `apiservers`.

## Solution

Add `apiservers` to the existing `config.openshift.io` RBAC rule in the
ClusterServiceVersion manifest with `get`, `list`, and `watch` verbs (matching
the existing rule for infrastructures and proxies).

## Files to Change

- `config/manifests/preview/secrets-store-csi-driver-operator.clusterserviceversion.yaml`
