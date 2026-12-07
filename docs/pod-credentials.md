# Pod Credentials

A token exchange needs:

- A Thalassa organization ID.
- A Thalassa service account ID.
- A projected Kubernetes JWT.

The recommended method uses the pod mutator.

## Enable the pod mutator

Enable the webhook with one of these methods:

- Use `values-incluster.yaml`.
- Use `values-webhook-only.yaml`.
- Set `webhook.enabled=true`.

The Kubernetes API server must reach the webhook Service.

## Select bindings for a pod

Add the webhook selector label:

```yaml
metadata:
  labels:
    thalassa.cloud/wif.use: "true"
```

Add an alias map:

```yaml
metadata:
  annotations:
    thalassa.cloud/wif.bindings: |
      {"observability":"observability-proxy","audit":"audit-reader"}
```

Each map key is a pod-local alias. Each map value is a `WorkloadIdentityBinding` name in the pod namespace.

An alias must be a lowercase DNS label. It can contain `-`. The maximum alias length is 50 characters.

A pod can select up to 16 bindings.

## Admission checks

The webhook checks each selected binding.

The webhook denies the pod when:

- The binding does not exist.
- The binding is not Ready.
- The binding status is stale.
- The binding is being deleted.
- The binding targets a different Kubernetes ServiceAccount.
- An injected environment variable conflicts with an existing value.
- An injected volume or mount path conflicts with an existing value.

## Injected environment variables

The webhook injects these variables for each alias:

```text
THALASSA_<ALIAS>_ORGANISATION_ID
THALASSA_<ALIAS>_SERVICE_ACCOUNT_ID
THALASSA_<ALIAS>_PROJECT_ID
THALASSA_<ALIAS>_SUBJECT_TOKEN_FILE
```

The project variable is present only when the controller uses a project.

The webhook converts `-` to `_` in environment variable names.

The alias `remote-write` produces:

```text
THALASSA_REMOTE_WRITE_SERVICE_ACCOUNT_ID
```

## Injected token volumes

The webhook creates one projected token volume for each alias.

The volume name is:

```text
thalassa-wif-<alias>
```

The mount path is:

```text
/var/run/secrets/thalassa/<alias>
```

The token file is:

```text
/var/run/secrets/thalassa/<alias>/token
```

The default token audience is `https://api.thalassa.cloud`.

Set `webhook.audience` to change the webhook audience. Keep this value in the controller trusted audience list.

## Admission failure policy

The default failure policy is `Ignore`. Kubernetes can create a pod when the webhook is unavailable.

Use the HA webhook values to set `failurePolicy: Fail`. This setting blocks pod creation when the webhook is unavailable.

## Use credentials without the webhook

You can use an identity ConfigMap. See [Workload Identity Bindings](workload-identity-bindings.md#use-an-identity-configmap).

You can also read identity values from `WorkloadIdentityBinding.status`. Mount a projected Kubernetes service account token in the application pod.
