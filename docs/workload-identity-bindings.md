# Workload Identity Bindings

A `WorkloadIdentityBinding` connects a Kubernetes ServiceAccount to a Thalassa workload identity.

The desired fields are at the root of the resource. They are not under a `spec` field.

## Create a binding

Create the Kubernetes ServiceAccount:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: observability-proxy
  namespace: monitoring
```

Create the binding:

```yaml
apiVersion: iam.thalassa.cloud/v1beta1
kind: WorkloadIdentityBinding
metadata:
  name: observability-proxy
  namespace: monitoring
serviceAccountName: observability-proxy
policyRef: observability:RemoteWriteAccess
scopes:
  - openid
```

Use a stable IAM policy identity for `policyRef` when possible.

You can use `roleRef` instead of `policyRef`. Organization roles are a transitional option.

## Configure optional fields

- `scopes` sets the allowed token scopes. The default is `openid`.
- `nameOverride` sets the Thalassa resource display name.
- `identityConfigMap` creates a ConfigMap for the binding.
- `deleteResources` deletes the managed Thalassa resources when you delete the binding.

The controller rejects wildcard policy, role, and scope values.

## Use multiple bindings

Multiple bindings can target the same Kubernetes ServiceAccount.

Each binding gets:

- A separate Thalassa service account.
- A separate federated identity.
- Separate policy or role bindings.

Each federated identity uses the same Kubernetes JWT subject:

```text
system:serviceaccount:<namespace>:<service-account>
```

The token exchange selects the Thalassa service account identity. This selection keeps the binding permissions separate.

## Check binding status

Use these commands:

```bash
kubectl get wib -n monitoring
kubectl describe wib observability-proxy -n monitoring
```

The binding is ready when:

- `status.phase` is `Ready`.
- The `Ready` condition is `True`.
- `status.observedGeneration` matches the resource generation.

The status contains these identity values:

- `serviceAccountID`
- `federatedIdentityID`
- `providerID`
- `policyID`
- `roleID`
- `organisationID`
- `projectID`

The pod mutator reads these values from the binding status.

## Use an identity ConfigMap

Set `identityConfigMap: true` on a binding. You can also set `controller.enableIdentityConfigMap=true` for all Ready bindings.

The controller creates this ConfigMap:

```text
wif-<binding-name>
```

The ConfigMap contains:

| Key | Requirement |
| --- | --- |
| `organisation-id` | Required |
| `service-account-id` | Required |
| `project-id` | Optional |

Mount the ConfigMap with a projected Kubernetes service account token.

Disabling `identityConfigMap` does not delete an existing ConfigMap. Deleting the binding deletes its owner-referenced ConfigMap.

See [the complete example](../examples/serviceaccount.yaml).
