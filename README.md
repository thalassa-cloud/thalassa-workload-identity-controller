# Thalassa Workload Identity Controller

> **Experimental** (`v1beta1`). APIs and behavior can change. Do not use this project in production.

The controller creates Thalassa Cloud workload identities for Kubernetes ServiceAccounts.

Each `WorkloadIdentityBinding` creates:

- A Thalassa service account.
- A federated identity.
- An IAM policy binding or an organization role binding.

Pods can exchange a projected Kubernetes JWT for a Thalassa bearer token. See [Workload Identity Federation](https://docs.thalassa.cloud/docs/iam/oidc/).

The controller does not create the cluster OIDC identity provider. Thalassa-managed clusters already have this provider. You must create the provider for other clusters.

## Components

The controller image can run two components:

- The reconciler manages Thalassa IAM resources.
- The pod mutator injects identity data and projected tokens.

Helm deploys each component with a separate ServiceAccount and separate RBAC.

## Documentation

- [Install the controller](docs/installation.md)
- [Create workload identity bindings](docs/workload-identity-bindings.md)
- [Configure pod credentials](docs/pod-credentials.md)
- [Configure access control](docs/security.md)
- [Develop and test](docs/development.md)

See [examples/serviceaccount.yaml](examples/serviceaccount.yaml) for a complete resource example.

## Deployment files

- [Helm chart](chart/thalassa-workload-identity-controller/README.md)
- [Flux deployment](deploy/flux/README.md)
- [Other deployment examples](deploy/README.md)

## License

See [LICENSE](LICENSE).
