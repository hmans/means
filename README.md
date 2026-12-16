# means

means manages collections of Markdown documents with structured metadata.
Use it for issue tracking, research notes, agent memory, and other document
workflows. It ships as a single Go binary with a CLI, terminal browser, and MCP
server for agents.

A collection is a directory of Markdown files with YAML frontmatter. Its
`MEANS.md` defines a JSON Schema for application data and provides workflow
guidance. The files are the source of truth: edit them with means, your editor,
or other tools. No managed daemon is required.

means is in early development. It includes:

- Document creation, editing, and deletion with stable IDs and stale-write checks.
- Full-text search, metadata filters, sorting and opt-in semantic search.
- Custom table columns, total counts and [counts by field](docs/guide.md#grouping-matches).
- A terminal browser with Markdown previews and links to related documents.
- Schema validation, [references and backlinks](docs/guide.md#document-references), and collection diagnostics.
- JSON input/output and a stdio MCP server.
- A public Go package for direct collection access.

## Install

Install with [mise](https://mise.jdx.dev/) from GitHub Releases:

```sh
mise use -g github:hmans/means@latest
```

Follow mise's [shell setup](https://mise.jdx.dev/installing-mise.html#shells)
instructions to make `means` available on your `PATH`. Omit `-g` to add means to
the current project's mise configuration instead.

Or install with Homebrew:

```sh
brew install --cask hmans/tap/means
```

To build from this checkout, install [mise](https://mise.jdx.dev/), then run:

```sh
mise install
mise deploy
```

This installs `means` into `~/.local/bin`; add that directory to your `PATH`.

### Ask your agent

Copy either prompt into your coding agent:

```text
Please set up project memory using means!
```

```text
I want to plan this project using means.
```

## Get started

Create a collection and add your first note:

```sh
means init --path ./notes
means create --path ./notes --title "My first note"
means list --path ./notes
means tui --path ./notes
```

Edit `notes/MEANS.md` to define your collection's schema and workflow.
Use `means edit <id> --path ./notes` to open a note in your editor.

Learn more:

- [Upgrade from 0.7 to 0.8](docs/guide.md#upgrading-from-07-to-08) for changes to tables,
  sorting and reference checks.
- If you still use 0.6, read the [0.7 migration steps](docs/guide.md#upgrading-from-06-to-07)
  before writing to a shared collection.
- [Usage guide](docs/guide.md) for collection design, search, and MCP setup.
- [Go integration guide](docs/go.md): use means from Go applications.
- `means help <command>`: command details and examples.
- `means help agents`: guidance for agents working with collections.

## This repository

means tracks its own work in the [issues collection](issues/). See
[AGENTS.md](AGENTS.md) for contributor instructions and run `mise test` for the
Go test suite. The [release guide](docs/releases.md) explains how to record
changes and prepare releases.

## License

Copyright 2026 the means contributors.

The project's source code, documentation, examples, and configuration are
licensed under the [Apache License, Version 2.0](LICENSE) (`Apache-2.0`).
