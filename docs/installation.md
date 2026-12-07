# Installation

## Requirements

You need:

- A Kubernetes cluster.
- A cluster OIDC identity provider in Thalassa Cloud.
- The `tcloud` CLI.
- Helm 3.
- cert-manager when you use the default webhook TLS configuration.

Collect these values:

```bash
ORG_ID=...
CLUSTER_ID=...
PROJECT_ID=...
```

`PROJECT_ID` is optional. An empty value selects organization-root IAM policies.

## Select a deployment mode

Use controller-only mode when the reconciler runs without the pod mutator.

Use in-cluster mode for a self-managed cluster. This mode runs the reconciler and the pod mutator.

Use webhook-only mode for a Thalassa-managed cluster. Thalassa runs the reconciler in the control plane.

The default Helm values enable controller-only mode.

## Bootstrap the controller

Complete this step when you run the reconciler. Skip this step for webhook-only mode.

```bash
tcloud iam workload-identity-federation bootstrap kubectl \
  --cluster "$CLUSTER_ID" \
  --namespace thalassa-system \
  --service-account thalassa-workload-identity-controller \
  --role iam:FullAccess \
  --scope api:read,api:write
```

Save the returned Thalassa service account ID:

```bash
CONTROLLER_THALASSA_SA_ID=...
```

## Install the CRDs

Install the CRDs before you install the controller chart:

```bash
helm upgrade --install thalassa-workload-identity-controller-crds \
  ./chart/thalassa-workload-identity-controller-crds \
  --namespace thalassa-system \
  --create-namespace
```

The release workflow publishes the charts under `oci://ghcr.io/thalassa-cloud/charts/`.

## Install controller-only mode

```bash
helm upgrade --install thalassa-workload-identity-controller \
  ./chart/thalassa-workload-identity-controller \
  --namespace thalassa-system \
  --create-namespace \
  --set thalassa.organisation="$ORG_ID" \
  --set thalassa.clusterIdentity="$CLUSTER_ID" \
  --set thalassa.serviceAccountId="$CONTROLLER_THALASSA_SA_ID" \
  --set thalassa.project="$PROJECT_ID"
```

## Install in-cluster mode

```bash
helm upgrade --install thalassa-workload-identity-controller \
  ./chart/thalassa-workload-identity-controller \
  --namespace thalassa-system \
  --create-namespace \
  -f chart/thalassa-workload-identity-controller/values-incluster.yaml \
  --set thalassa.organisation="$ORG_ID" \
  --set thalassa.clusterIdentity="$CLUSTER_ID" \
  --set thalassa.serviceAccountId="$CONTROLLER_THALASSA_SA_ID"
```

## Install webhook-only mode

```bash
helm upgrade --install thalassa-workload-identity-webhook \
  ./chart/thalassa-workload-identity-controller \
  --namespace thalassa-system \
  --create-namespace \
  -f chart/thalassa-workload-identity-controller/values-webhook-only.yaml
```

## Configure the chart

The main Helm values are:

| Value | Requirement | Purpose |
| --- | --- | --- |
| `thalassa.organisation` | Reconciler | Sets the Thalassa organization. |
| `thalassa.clusterIdentity` | Reconciler | Selects the cluster OIDC provider. |
| `thalassa.serviceAccountId` | Reconciler | Sets the controller Thalassa service account. |
| `thalassa.project` | Optional | Sets the project for IAM policy operations. |
| `controller.enabled` | Optional | Enables the reconciler. Default: `true`. |
| `webhook.enabled` | Optional | Enables the pod mutator. Default: `false`. |
| `webhook.failurePolicy` | Optional | Sets the admission failure policy. Default: `Ignore`. |
| `metrics.secure` | Optional | Enables metrics authentication and authorization. Default: `true`. |
| `enableServiceMonitor` | Optional | Creates Prometheus Operator ServiceMonitors. |
| `controller.enableIdentityConfigMap` | Optional | Creates one identity ConfigMap for each Ready binding. |
| `controller.allowedPolicies` | Optional | Limits the allowed IAM policies. |
| `controller.allowedRoles` | Optional | Limits the allowed organization roles. |
| `controller.watchNamespaces` | Optional | Limits the watched namespaces. |

Use the HA webhook values when the webhook must fail closed:

```bash
-f chart/thalassa-workload-identity-controller/values-webhook-ha.yaml
```

This file sets two replicas, a PodDisruptionBudget, and `failurePolicy: Fail`.

## Configure webhook TLS

The default configuration uses cert-manager.

You can use an existing TLS Secret. The Secret must contain `tls.crt` and `tls.key`.

```bash
--set webhook.certManager.enabled=false \
--set webhook.tls.secretName=my-webhook-certs
```

## Verify the installation

Check the reconciler:

```bash
kubectl -n thalassa-system rollout status \
  deploy/thalassa-workload-identity-controller-controller
```

Check the pod mutator:

```bash
kubectl -n thalassa-system rollout status \
  deploy/thalassa-workload-identity-controller-webhook
```

Review the reconciler logs:

```bash
kubectl -n thalassa-system logs \
  deploy/thalassa-workload-identity-controller-controller \
  -c manager
```

See the [Flux deployment guide](../deploy/flux/README.md) for Flux examples.
