# go-task

Command-line task manager built with Go, designed as a study project focused on Go fundamentals, CLI development, JSON persistence, cross-platform compilation, and automated software distribution using GoReleaser and GitHub Actions.

## Stack

- Go
- GoReleaser
- GitHub Actions

## Features

- Add tasks.
- List registered tasks.
- Mark tasks as completed.
- Remove tasks.
- Persist tasks locally using JSON.
- Store application data in the user's configuration directory.
- Build executables for macOS, Linux, and Windows.
- Automate releases and binary distribution through GitHub Actions and GoReleaser.

## Installation

Download the archive matching your operating system and processor architecture from the [GitHub Releases](https://github.com/mateustapias/go-task/releases) page.

Extract the archive and make the executable available in your system's `PATH` to run `go-task` from any directory.

## Usage

```bash
go-task add "Study Go"
go-task list
go-task done 1
go-task remove 1
```

## Data persistence

Tasks are stored in a JSON file inside the user's operating system configuration directory.

The application resolves the appropriate directory using Go's `os.UserConfigDir()`, avoiding dependence on the current working directory or the location from which the CLI is executed.

## Releases

Releases are automated using GoReleaser and GitHub Actions.

Pushing a version tag triggers a workflow that runs the test suite, builds executables for supported operating systems and architectures, generates compressed archives and SHA-256 checksums, and publishes a GitHub Release.

```bash
git tag v0.2.0
git push origin v0.2.0
```
