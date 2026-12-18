# budget-dashboard

A dashboard for tracking a personal budget.

The project is a new Go module, and the entry point in `cmd/budget-dashboard`
is a skeleton that does not yet implement the dashboard.

## Usage

Build the binaries for every supported platform into `.local/builds`:

```sh
make build
```

Run the application from source:

```sh
go run ./cmd/budget-dashboard
```

## Development

| Command              | Purpose                                           |
| -------------------- | ------------------------------------------------- |
| `make lint`          | Run every linter CI runs except the prose one.    |
| `make test`          | Run the tests with the race detector.             |
| `make test-mutation` | Run mutation testing on the changes since `main`. |
| `make format`        | Format the YAML and Go files.                     |
| `make update`        | Update the Go dependencies.                       |
| `make clean`         | Remove the local build artifacts.                 |

`make lint` and `make format` need `yamlfmt`, `yamllint`, `actionlint`, and
`shellcheck` installed locally. `golangci-lint` and `govulncheck` are fetched
with `go run`. CI lints prose with the `craigsloggett/lint-prose` action.

## License

Released under the [MIT License](LICENSE).
