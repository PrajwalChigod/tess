# tess

experimental plugin for tmux

A tmux with db for data persistence across for eternity


## Development

Development is containerized — you don't need Go or tmux installed on your
host, just Docker and [`task`](https://taskfile.dev) (`brew install go-task`
or `go install github.com/go-task/task/v3/cmd/task@latest`).

```bash
task docker:shell   # build the dev image + drop into a shell in the container
task docker:test    # run the test suite inside the dev container
task docker:lint    # run golangci-lint inside the dev container
task docker:run     # go run . inside the dev container
```

Inside the container (or with a local Go 1.26+ toolchain), the usual
tasks apply:

```bash
task build      # build ./dist/tess
task run        # go run .
task test       # unit + integration tests, with coverage
task lint       # golangci-lint
task fmt        # gofmt + goimports
task check      # fmt + vet + lint + test
```

Run `task --list` for the full command list.
