# AgentSandbox

AgentSandbox is an open-source project for running AI agent workloads with clear security boundaries, observable activity, and policy-driven controls.

The project is being built in stages. The first milestone is a small policy-validation CLI. Later milestones will add a runtime, stronger isolation options, network and filesystem monitoring, and a dashboard.

## Current status

The project is at an early development stage. The current CLI validates a JSON policy file. It does not run agents, create containers, or enforce isolation.

## Requirements

- Go 1.22 or newer

## Try it

```sh
go run ./cmd/agentsandbox policy-check examples/policy.json
```

Print the CLI version:

```sh
go run ./cmd/agentsandbox version
```

## Policy fields

- `name`: a human-readable policy name
- `network_mode`: `deny` or `allowlist`
- `filesystem_mode`: `read-only` or `workspace`
- `max_processes`: a positive process limit

This validator checks policy shape only. A valid policy is not a security guarantee and is not enforced against a workload yet.

## Project principles

- Treat agent workloads as untrusted.
- Prefer explicit permissions over broad access.
- Make security-relevant activity observable.
- Fail closed when a security decision cannot be made.
- Be clear about what is implemented and what is still planned.

## Development

Run the test suite:

```sh
go test ./...
```

## License

This project is licensed under Apache 2.0. See [LICENSE](LICENSE).
