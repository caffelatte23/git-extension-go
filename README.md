<h1 align="center">git-extension-go</h1>

<p align="center">
  <strong>Interactive TUI Git subcommand extensions written in Go.</strong><br>
  Powered by <a href="https://charm.land/">Bubble Tea v2</a>.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8.svg" alt="Go 1.27+">
  <img src="https://img.shields.io/badge/TUI-Bubble%20Tea%20v2-FF5F87.svg" alt="TUI: Bubble Tea v2">
</p>

---

`git-extension-go` is a collection of lightweight, interactive Git subcommands built in Go. Any binary named `git-<name>` on your `PATH` can be invoked directly as `git <name>`.

## Commands

### `git-dbranch`

Interactively select and safely delete local Git branches (excluding the currently checked-out branch) using `git branch -d`.

- Lists all local branches except `HEAD` via `git for-each-ref`.
- Multi-select TUI with keyboard navigation.
- Safe deletion (`git branch -d`), preventing accidental loss of unmerged work.

## Installation

### Prerequisites

- **Go 1.27+**
- **Git**

### Install via `go install`

```sh
go install github.com/caffelatte23/git-extension/cmd/git-dbranch@latest
```

Or build from source:

```sh
git clone https://github.com/caffelatte23/git-extension-go.git
cd git-extension-go
go install ./cmd/git-dbranch
```

Make sure `$(go env GOPATH)/bin` is in your `PATH`.

## Usage

Run from inside any Git repository:

```sh
git dbranch
```

### Keybindings

| Key | Action |
| --- | --- |
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `Space` | Toggle selection |
| `Enter` | Delete selected branches (`git branch -d`) |
| `q` / `Ctrl+C` | Cancel and exit |

## Project Structure

```text
.
├── cmd/
│   └── git-dbranch/    # CLI entrypoint and tests
└── internal/
    └── ui/             # Bubble Tea v2 multi-select TUI model
```

## Development

```sh
go test ./...
go build ./...
```
