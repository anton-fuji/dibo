<h1 align="center"> dibo </h1>
<p align="center">
  <img src="https://github.com/anton-fuji/dibo/blob/main/img/dibo-icon.png" alt="dibo icon" width="160">
</p>

<p align="center">
  <strong>English</strong> · <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img src="https://img.shields.io/github/go-mod/go-version/anton-fuji/dibo?filename=go.mod&style=flat-square" alt="Go Version">
  <a href="https://github.com/anton-fuji/dibo/releases/latest"><img src="https://img.shields.io/github/v/release/anton-fuji/dibo?style=flat-square" alt="GitHub release (latest by date)"></a>
  <a href="https://github.com/anton-fuji/dibo/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/anton-fuji/dibo/ci.yml?logo=github&style=flat-square" alt="GitHub Workflow Status"></a>
  <a href="https://goreportcard.com/report/github.com/anton-fuji/dibo"><img src="https://goreportcard.com/badge/github.com/anton-fuji/dibo?style=flat-square" alt="Go Report Card"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/anton-fuji/dibo?style=flat-square" alt="LICENSE"></a>
</p>


`dibo` (dockerignore boilerplates) is a simple CLI tool written in Go for generating `.dockerignore` files from reusable templates.

It is inspired by [**gibo**](https://github.com/simonwhitaker/gibo?tab=readme-ov-file), but focused specifically on Docker.
With `dibo`, you can quickly create a `.dockerignore` tailored to your project by combining multiple templates.

## Quick start

```sh
go install github.com/anton-fuji/dibo@latest
cd /path/to/your/project
dibo init -i
```

Type a keyword to narrow the list, use Tab to select templates, and press Enter to generate `.dockerignore`. Homebrew and Nix users can follow the [installation options](#installation). For shell setup, see [Shell completion](#shell-completion).

# Features
🚀 Fast and simple — Just one command to generate .dockerignore
<br>
📦 Built-in templates — Common languages and frameworks included
<br>
🔧 Flexible — Combine multiple templates as needed
<br>
🔒 Secrets template — Keep credentials, keys, and `.env` files out of your image
<br>
🔠 Case-insensitive — `dibo init go` and `dibo init Go` both work
<br>
🛡️ Safe by default — Won't overwrite an existing `.dockerignore` unless you ask
<br>
⌨️ Shell completion — bash / zsh / fish / powershell
<br>
💡 Built-in interactive selection — Search and choose multiple templates as you type
 
# Installation
### Using Go 
```sh
go install github.com/anton-fuji/dibo@latest
```
 
### Using Homebrew
```sh
brew install anton-fuji/tap/dibo
```

Homebrew installs the published binary without a Go dependency.

Homebrew 6 and later require explicit trust for third-party taps. The fully
qualified command above trusts only the `dibo` formula.
 
### Using Nix (Flakes)
You can run `dibo` directly or install it using Nix Flakes.
 
#### Run without installing
```sh
nix run github:anton-fuji/dibo -- list
```
 
#### Install to your profile
```
nix profile install github:anton-fuji/dibo
```
 
#### Use in a temporary shell
```
nix shell github:anton-fuji/dibo
```
 
 
# usage
Template names are **case-insensitive** — `go`, `Go`, and `GO` all resolve to the same template.

## Development tasks

See the [contribution guide](./CONTRIBUTING.md) for the repository layout, template changes, and local checks. This repository uses [just](https://just.systems/) as its task runner.

```sh
nix develop
just check    # format, lint, test, and build
just run detect
```

## Release

Release Please runs after every merge to `main`. It creates a release PR when there are release-worthy changes, and every generated release uses a patch version bump. Documentation- and maintenance-only commits do not create a release. Merging the release PR creates the version tag and triggers GoReleaser to publish the GitHub Release and Homebrew Formula.

The repository Actions secret `HOMEBREW_TAP_GITHUB_TOKEN` must have write access to both this repository and `anton-fuji/homebrew-tap`.
 
## Generate .dockerignore
Generate `.dockerignore` for your project. Templates are combined in the order given, preserving the effect of exception rules.
```sh
# Single template
dibo init Go
 
# Multiple templates
dibo init Go Node
 
# Keep secrets out of your image
dibo init Go Secrets

# Auto-detect the current project and ask before generating
dibo init

# Auto-detect nested projects in a monorepo
dibo init --recursive
```

When no templates are provided, `init` detects the project type, shows the
evidence and recommended templates, and asks for confirmation before writing.
With `--recursive`, dibo adds rules for each detected project directory. For
example, a Node project in `apps/web` gets `apps/web/node_modules/`. Detection
skips dependency and build directories such as `node_modules`, `vendor`, `target`, and `dist`.
The `Secrets` template applies at every depth and keeps `.env.example` and `.env.sample` as exceptions.

If any template name is unknown, `init` stops before creating or modifying the output file, including with `--force` or `--append`.
 
By default `init` will **not** overwrite an existing `.dockerignore`. Use a flag to change that:
 
| Flag | Description |
| --- | --- |
| `-f`, `--force` | Overwrite the file if it already exists |
| `-a`, `--append` | Append to the file instead of overwriting |
| `-o`, `--output <path>` | Write to a different path (default: `.dockerignore`) |
 
```sh
dibo init Go --force
dibo init Node --append
dibo init Go -o build/.dockerignore
```

### Complete template names with Tab

Type `dibo init py` and press Tab to complete Python. After `dibo init Go `, Tab lists the remaining templates. See [Shell completion](#shell-completion) for setup.

### Interactive selection

Run `dibo init -i` and type a name or keyword, such as `js` for Node or `creds` for Secrets. Use the arrow keys to move and Tab to select multiple templates. Enter confirms your selection or chooses the highlighted template if none are selected. Esc cancels.

For piped input, provide a comma-separated list of template names or menu numbers.

```sh
printf '%s\n' 'Common,Go,Secrets' | dibo init -i
```
 
## List Templates
Show a list of available templates.
```sh
dibo list
```
 
## Search Templates
Filter templates by keyword (case-insensitive substring match).
```sh
dibo search ru     # -> Ruby, Rust
```

## Detect a project

Detect supported project files in a directory, show the evidence used for detection, and print the recommended template set. Add `--write` to generate the file in that directory. Add `--recursive` to include nested projects in a monorepo.

```sh
dibo detect
# Detected: Go
# Detection evidence:
#   Go: go.mod
# Recommended templates: Common, Go, Secrets
# Create it with: dibo init Common Go Secrets

dibo detect ./api
# Create it with: dibo init Common Go Secrets --output api/.dockerignore

dibo detect ./api --write
dibo detect --recursive
```

`detect` recognizes C/C++, Go, Node.js, Python, Ruby, Rust, Java/Kotlin, PHP, .NET, Elixir, Dart/Flutter, Swift, and Scala projects. It recommends `Common` and `Secrets` in addition to each detected language template.

## Check a .dockerignore

`check` evaluates representative secret paths at the context root and in each detected project directory. It also checks build artifacts relative to each project. It exits non-zero if any of these paths would be included. Use `dibo explain` to inspect a specific path.

```sh
dibo check
dibo check ./api
dibo check --file docker/.dockerignore
```

## Explain a path

See whether the ignore rules exclude a path and which line last changed the result. A path can be checked before it exists.

```sh
dibo explain .env config/.env.example
dibo explain --context ./api --file docker/build.Dockerfile.dockerignore .env
```

Paths and relative `--file` values are resolved against the build context. The command uses the context's `.dockerignore` by default. Pass `--file` explicitly to inspect a Dockerfile-specific ignore file.
 
## Dump a template
Output the contents of a specified template to stdout.
```sh
dibo dump <template> [<template>...]
```
 
## Shell completion
`dibo` supports Bash, Zsh, Fish, and PowerShell. The Homebrew and Nix packages install completion scripts for Bash, Zsh, and Fish. For manual setup, run `dibo completion --help` or load the script in your current shell:
```sh
# zsh (current shell)
source <(dibo completion zsh)
 
# bash (persist)
dibo completion bash > /etc/bash_completion.d/dibo
```
Run `dibo completion --help` for instructions for your shell.
 
## typical usage
If you want to generate `.dockerignore` for Go:
```sh
dibo init Go
```
 
## List Templates

| Template | Description |
| --- | --- |
| `Common` | Shared defaults (VCS dirs, OS junk, editor files, logs, etc.) |
| `Secrets` | Credentials, keys, certificates, and `.env` files |
| `C` | C / C++ projects |
| `Dart` | Dart / Flutter projects |
| `Elixir` | Elixir projects |
| `Go` | Go projects |
| `Node` | Node.js / JavaScript |
| `Python` | Python |
| `Ruby` | Ruby / Rails |
| `Rust` | Rust |
| `Java` | Java / Kotlin |
| `PHP` | PHP |
| `Scala` | Scala projects |
| `Swift` | Swift projects |
| `dotNet` | .NET |


# LICENSE
[MIT](https://github.com/anton-fuji/dibo/blob/main/LICENSE)
