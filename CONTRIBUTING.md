# Contributing to dibo

## Run locally

Install the Go version specified in [go.mod](./go.mod), or run `nix develop` to load the development tools. Run `go run . --help` to try the CLI from your checkout. Run `just check` before opening a pull request. It formats the code, runs lint and tests, and builds into `dist/`.

When Go dependencies change, run `go mod tidy` and `just vendor`. Include `go.mod`, `go.sum`, and the vendored changes in the same pull request so Homebrew and Nix can build with the checked-in dependencies.

## Change or add a template

1. Add or edit the `.dockerignore` file in [internal/templates](./internal/templates).
2. Add the name, completion description, and search keywords in [catalog.go](./internal/templates/catalog.go) when adding a template.
3. Add detection markers in [internal/project](./internal/project/detect.go) if the template can be automatically detected. Keep representative paths in [check.go](./cmd/check.go) aligned with what the template excludes.
4. Update the template list in [README.md](./README.md) and [README.ja.md](./README.ja.md). Generate a sample with `go run . dump YourTemplate`. For an exclusion or exception change, include an example path and its expected result in the pull request.

The CLI, completion, and terminal picker are in [cmd](./cmd). Shared ignore-file I/O and rule evaluation are in [internal/dockerignore](./internal/dockerignore).

## Report a bug

Include the output of `dibo --version`, your operating system and shell, your installation method, and the smallest command that reproduces the issue. For an ignore rule issue, include a minimal set of patterns and a sample path. Replace private names and credentials with examples.
