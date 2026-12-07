# Access Control

## Kubernetes RBAC

Limit write access to `WorkloadIdentityBinding` resources.

Give this access only to platform operators and trusted GitOps identities:

```yaml
apiGroups:
  - iam.thalassa.cloud
resources:
  - workloadidentitybindings
verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

Application teams can manage Kubernetes ServiceAccounts without Thalassa IAM write access.

A pod can select any Ready binding that targets its Kubernetes ServiceAccount. Do not share a ServiceAccount between workloads with different trust levels.

## Binding restrictions

The CRD rejects:

- A binding without `policyRef` or `roleRef`.
- A wildcard policy.
- A wildcard role.
- A wildcard scope.

Use `controller.allowedPolicies` to restrict IAM policies.

Use `controller.allowedRoles` to restrict organization roles.

An empty allowlist permits all references.

## Controller Thalassa permissions

The controller uses its bootstrapped Thalassa service account.

Grant `iam:FullAccess` only at the required project or organization scope. See [API authorization](https://docs.thalassa.cloud/docs/iam/api-authorization/).

The controller needs:

| API area | Access |
| --- | --- |
| Service accounts | List, create, and delete |
| Federated identities | List, create, update, and delete |
| Federated identity providers | List |
| IAM policies and bindings | Get or list policies; list, create, and delete bindings |
| Organization roles and bindings | Required only when you use `roleRef` |

The controller federated identity needs the `api:read` and `api:write` scopes.

## Resource deletion

Set `deleteResources: true` when deletion of a binding must delete its Thalassa resources.

The default value is `false`. This default prevents accidental cloud resource deletion.

The controller uses binding-specific ownership labels. It deletes only resources that belong to the selected binding.

## Webhook security

The webhook reads `WorkloadIdentityBinding.status`. It does not use ServiceAccount annotations for binding identity values.

The webhook verifies:

- The binding namespace.
- The target ServiceAccount.
- The binding generation.
- The Ready condition.
- The required identity values.

Use `webhook.failurePolicy=Fail` when a pod must not start without injected credentials.

The Helm chart runs the webhook as a non-root user. It uses a read-only root filesystem and drops all Linux capabilities.

## Metrics

Secure metrics are enabled by default.

The metrics endpoint uses Kubernetes authentication and authorization.

Do not disable secure metrics on an untrusted network.
