# Development

## Requirements

Install the Go version from `go.mod`.

Install Helm to run the chart tests.

## Generate API files

Run:

```bash
make generate
```

This command generates:

- Kubernetes deepcopy methods.
- The `WorkloadIdentityBinding` CRD.
- The CRD Helm chart template.

Commit generated files with the API source changes.

## Format and validate code

Format the Go code:

```bash
make fmt
```

Run Go static checks:

```bash
make vet
make lint
```

## Run tests

Run all unit tests:

```bash
make test
```

The chart tests need the `helm` command.

Run race detection before a release:

```bash
go test ./... -race
```

## Build the binary

Run:

```bash
make build
```

The binary is written to `bin/manager`.

## Build a local image

Run:

```bash
make docker-build
```

This command builds the image without mounting a local directory into a container.

## Create a release snapshot

Install GoReleaser. Then run:

```bash
make snapshot
```

The snapshot artifacts are written to `bin/`.

## Project layout

- `api/` contains the Kubernetes API types.
- `cmd/` contains the controller entry point.
- `internal/controller/` contains the reconcilers.
- `internal/webhook/` contains the pod mutator.
- `internal/wif/` contains Thalassa workload identity logic.
- `chart/` contains the Helm charts.
- `deploy/` contains deployment examples.
- `examples/` contains Kubernetes resource examples.
