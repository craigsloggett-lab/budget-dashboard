# budget-dashboard

A dashboard for tracking a personal budget.

The dashboard shows one month of income, spending and transactions from a
built-in set of sample bank transactions.

## Usage

Run the dashboard from source:

```sh
go run ./cmd/budget-dashboard
```

Then open <http://localhost:8080> in a browser. The page shows the current
month and links to the previous and the next month. Open a given month with
the `month` query parameter, as in <http://localhost:8080/?month=2026-11>.

| Flag     | Default          | Purpose                                         |
| -------- | ---------------- | ----------------------------------------------- |
| `-addr`  | `localhost:8080` | The address to listen on.                       |
| `-month` | Current month    | The month to show by default, as in `2026-11`.  |

Build the binaries for every supported platform into `.local/builds`:

```sh
make build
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
