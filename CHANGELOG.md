# means Changelog

## 0.8.0

### Fixes

- `refs`, the TUI and `doctor` now use all matching `anyOf` branches and the single matching `oneOf` branch. For conditional schemas, only the selected `then` or `else` branch contributes links. Markers in the `if` condition no longer create links. Each field appears once. ([#71](https://github.com/hmans/means/pull/71))

### Features

- Use `means list --count` or `means search --count` to get the total number of matching documents before pagination. JSON and MCP (`count: true`) return the total with file diagnostics so you can spot excluded documents. ([#67](https://github.com/hmans/means/pull/67))
- Git worktrees now reuse embeddings for matching titles and bodies. Run `means embed` once in an existing checkout to share its cached vectors without paying to regenerate them. ([#73](https://github.com/hmans/means/pull/73))
- Use `--columns @id,@title,status` with `list` and `search` to choose which fields appear in text tables. Tables now use the selected view’s columns and put the document ID first if the view omits it. JSON and MCP results still include all metadata. ([#66](https://github.com/hmans/means/pull/66))
- Use `means refs <id>` or the read-only MCP `refs` tool to see which documents link to an ID and where it links. Each result includes the source field and the other document’s ID and title. Unresolved targets stay visible so you can check links before deleting or moving documents. ([#64](https://github.com/hmans/means/pull/64))
- Use `means list --group-by priority` or `means search schema --group-by status` to see counts per field value across all matches. JSON and MCP (`group_by`) include the total, groups and file diagnostics. Sorting and grouping now match equivalent numbers such as `2` and `2.0` to the same enum entry. ([#68](https://github.com/hmans/means/pull/68))
- Press `l` or click Links in `means tui` to browse outgoing references and backlinks. Follow a link with Enter, even outside the current filters, and use Esc to return to the previous document. Unresolved targets remain visible. ([#69](https://github.com/hmans/means/pull/69))

## 0.7.0

### Fixes

- ⚠️ **BREAKING CHANGE:** Means no longer loads `.env` files. Previously a collection's `.env` could set any environment variable, so a cloned or shared collection could choose the program `means edit` runs or redirect embedding requests, along with your API key, to another host. If you kept `OPENAI_API_KEY`, `OPENROUTER_API_KEY`, `MEANS_EMBEDDING_API_KEY`, `MEANS_EMBEDDING_BASE_URL`, or other variables in a `.env` file, set them in your shell or MCP host environment instead, or load the file with a tool such as mise or direnv. ([#50](https://github.com/hmans/means/pull/50))
- Creating or updating a document no longer silently changes frontmatter values that YAML reads back differently. Strings containing the Unicode line breaks NEL, LS, or PS (including titles), DEL and C1 control characters, or a leading tab are now stored exactly. Numbers outside the float64 range, such as `1e400`, were previously stored as strings; they are now rejected with an error that names the field, and nothing is written. ([#50](https://github.com/hmans/means/pull/50))
- Keep stored embeddings when a document is created, updated, appended to, or deleted
  while the embedding provider, model, dimensions, or endpoint differ from the ones the
  cache was built with. Previously one such write, for example under a temporary
  `MEANS_EMBEDDING_BASE_URL`, emptied `.means/embeddings.jsonl` and every vector had to
  be regenerated. These writes now leave the cache untouched and make no embedding
  request; only `means embed` replaces vectors from another profile. Run `means embed`
  afterwards to embed documents written in the meantime. ([#50](https://github.com/hmans/means/pull/50))

### Features

- ⚠️ **BREAKING CHANGE:** Documents now record `created_at` and `updated_at`. Means sets both on creation and bumps `updated_at` whenever a document changes, including appends and body edits. Use them in `--where` and views (for example `created_at != nil and date(created_at) > now() - duration("168h")`), sort with `--sort -@updated_at`, or show them as view columns. Documents created earlier have no `created_at` and gain `updated_at` on their next write. Body-only edits now rewrite the frontmatter, so YAML comments and formatting there are no longer kept. Older means versions cannot read documents that have these fields. ([#60](https://github.com/hmans/means/pull/60))
- ⚠️ **BREAKING CHANGE:** Filter list and search by document timestamps with `--after @updated_at=2026-10-01T00:00:00Z` or the other datetime flags. MCP list and search accept the same fields in `datetime`. Plain `created_at` and `updated_at` still select data fields. Datetime filters now reserve a leading `@` for document timestamps. For data keys starting with `@`, use `where` with bracket notation such as `data["@due"]`. ([#61](https://github.com/hmans/means/pull/61))
- Sorting by a field whose schema declares an `enum` now follows the enum order instead of alphabetical order. For example, with `enum: [low, normal, high, urgent]`, `--sort -priority` lists urgent items first. In both directions, unknown values follow the declared values. Missing and null values come last. ([#58](https://github.com/hmans/means/pull/58))
- Apply a collection view from the command line or MCP: `means list --view "Open work"` and `means search <query> --view ...` (MCP `view`) reuse the filter of a named `app.views` entry in MEANS.md, combined with other filters. `info --json` and MCP `info` now list the available views. ([#59](https://github.com/hmans/means/pull/59))
- Filter `list` and `search` with Expr expressions, the same language MEANS.md views use. Pass `--where 'data.status in ["todo", "in_progress"] and not ("tui" in (data.tags ?? []))'` on the CLI, or `where` to the MCP `list` and `search` tools. Expressions see `id`, `title`, `body`, `data`, and `now()`, combine with `--filter` and datetime flags using AND, and apply before offsets and limits in every search mode. Invalid expressions, evaluation errors, and non-boolean results fail the request with a clear error. ([#55](https://github.com/hmans/means/pull/55))
- Add `means set <id> KEY=VALUE` to change data fields or the title in one step, without reading a hash first. Use dots for nested fields, `KEY=null` to delete, and `KEY+=VALUE` / `KEY-=VALUE` to add to or remove from arrays such as tags. Pass `--hash` to require a specific version. ([#54](https://github.com/hmans/means/pull/54))
- Set a default order for a named view with `sort: [-data.priority, created_at]` in MEANS.md. The terminal browser, CLI and MCP use this order. Explicit sort keys override it for list and search. ([#61](https://github.com/hmans/means/pull/61))
- List and search can now sort results by metadata. Use data keys directly and prefix document fields with `@`, as in `means list --sort status,-@updated_at`. A leading `-` sorts descending. The equivalent MCP sort array is `["data.status","-updated_at"]`. Sorting applies before offset and limit, places missing values last, and keeps results deterministic. In full-text and semantic search, a sort replaces relevance order. ([#57](https://github.com/hmans/means/pull/57))
- Mark schema fields that hold document IDs with `x-means-ref: true` (for example `parent` or `blocked_by` items). Writes reject values that are not document IDs, and `doctor` reports references to documents that do not exist in the collection. ([#56](https://github.com/hmans/means/pull/56))

## 0.6.0

### Fixes

- Simplify terminal browsing with arrow-key navigation and q to quit. Remove the experimental colon command bar, Vim-style j/k navigation, and the leading slash in the focused search field; search, filters, views, and mouse controls remain available through direct shortcuts. ([fa8c132](https://github.com/hmans/means/commit/fa8c1329d8da67941469e34715781392573b1739))
- Fix stale TUI content and data previews after external edits when input or
  resizing occurs during a collection view refresh. ([#46](https://github.com/hmans/means/pull/46))

### Features

- List documents in pages with `--offset` and `--limit`. Offset skips valid matches
  after filters, while every page reports all malformed and duplicate document
  diagnostics. MCP `list` also accepts `offset`. ([#42](https://github.com/hmans/means/pull/42))
- Append text to document bodies with `means append`, using inline text, a file,
  stdin, or JSON input. Means handles append locking and conflict checks internally
  and preserves frontmatter formatting. Supply an optional content hash to require
  a specific version. Go applications can use `Collection.Append` with the same
  checks. ([#45](https://github.com/hmans/means/pull/45))
- Go applications can now import `github.com/hmans/means/collection` to create,
  read, update, delete, search, and validate Markdown collections directly. The
  public API includes cancellable operations, hash-checked writes, schema and
  workflow updates, and explicit opt-in embedding settings. ([#44](https://github.com/hmans/means/pull/44))
- Go applications can watch collections for external changes with
  `collection.Watch`. Notifications include document and configuration changes,
  respect nested collection boundaries, and stop when the caller cancels its
  context. The means TUI uses the same watcher. ([#47](https://github.com/hmans/means/pull/47))

## 0.5.0

### Fixes

- CLI JSON errors now remain structured after malformed flag values, and unknown
  schema or instructions subcommands fail instead of reporting success. Array
  filters now compare complete values, including objects nested inside arrays,
  while preserving numeric precision. ([#41](https://github.com/hmans/means/pull/41))
- Show application data as highlighted YAML above document content in the terminal
  browser. The panels start with a one-third/two-thirds height split, scroll
  separately, and have a draggable separator. ([#39](https://github.com/hmans/means/pull/39))

### Features

- Agents can now replace the MEANS.md workflow body through `instructions set` or
  MCP `instructions_set`. Whole-file hashes reject stale writes while preserving
  frontmatter and permissions. MCP `info` now returns the exact editable body in
  `instructions` and general tool guidance separately in `usage`. ([#37](https://github.com/hmans/means/pull/37))
- Quit the TUI immediately with Ctrl+D from any view, search, picker, or the command bar. ([#38](https://github.com/hmans/means/pull/38))

## 0.4.2

### Fixes

- Move the TUI Clear button into the top toolbar and remove the empty status row during text search. ([#35](https://github.com/hmans/means/pull/35))

## 0.4.1

### Fixes

- Remove macOS quarantine during Homebrew installation so means can run without a manual workaround. ([#33](https://github.com/hmans/means/pull/33))

## 0.4.0

### Features

- ⚠️ **BREAKING CHANGE:** Use one command help reference for people and agents, with the same content in text and JSON. Bare means shows a banner, pointers to means help and means help mcp, and grouped commands. Legacy audience-specific help routes remain hidden aliases; their JSON uses the standard command/description/usage response instead of guide. ([#20](https://github.com/hmans/means/pull/20))
- ⚠️ **BREAKING CHANGE:** Move embedding settings from MEANS.md to the machine-local Means user config.
  On first use, create a commented, disabled config at
  $XDG_CONFIG_HOME/means/config.yaml (default ~/.config/means/config.yaml) without
  overwriting existing files. Settings apply to all collections; CLI reloads them
  per invocation and MCP loads them at startup. Move legacy collection embedding
  blocks into the user config and remove them from MEANS.md. ([#19](https://github.com/hmans/means/pull/19))
- Install means with Homebrew using `brew install --cask hmans/tap/means`. ([#29](https://github.com/hmans/means/pull/29))
- Add `means help agents` with an embedded, version-matched guide to collection
  structure, MEANS.md authoring, schemas, workflows, and agent discovery. The guide
  works without a collection or user configuration and supports text and JSON help. ([#26](https://github.com/hmans/means/pull/26))
- Add timezone-aware datetime range filters to CLI and MCP search, including exclusive and inclusive before/after comparisons in every search mode. ([#17](https://github.com/hmans/means/pull/17))
- Use `:` in the TUI to open a command pane with help, visible errors, and Tab
  completion for commands and view names. Quit with `:quit`, `:q`, or Ctrl+C;
  bare `q` no longer exits accidentally. Use `:home` or Esc while browsing to
  leave a view without clearing search and filters, and `:clear` or the `x`
  keyboard shortcut to clear them without leaving the view. Active views now
  use their name as the document pane title, without an extra heading row. ([#32](https://github.com/hmans/means/pull/32))
- Browse collections with `means tui`: Markdown previews, live text search,
  metadata filters, and document diagnostics. Use the keyboard or mouse, resize
  the panes, and filter array fields by individual items with document counts.
  External file and schema changes refresh the browser automatically while
  preserving the current search, selection, and scroll position. ([#21](https://github.com/hmans/means/pull/21))
- Load optional collection and working-directory .env files for CLI and MCP startup, preserving existing environment variables. ([8031312](https://github.com/hmans/means/commit/8031312d3624d20588599c2feb6ca1c923bd94a0))
- Add collection info, editor-based document updates, title/body creation, direct delete hashes, raw viewing, list filters, grouped commands, and focused command help. Informational commands no longer read or create user configuration; existing structured document inputs remain supported. ([#20](https://github.com/hmans/means/pull/20))
- Define experimental TUI views in `MEANS.md` under `app.views`, with Expr filters
  and configurable columns. Switch views with a searchable picker; edits reload
  automatically, and an invalid view does not prevent other views from working. ([#23](https://github.com/hmans/means/pull/23))

## 0.3.0

### Features

- Extend means doctor with offline warnings for missing or stale document embeddings, orphaned vectors, and corrupt or incompatible embedding caches. Reports include a means embed repair hint and preserve all files. Embedding findings appear as WARNING in text and in a separate JSON warnings array; warnings alone exit 0. Document validation errors and failures to complete the check still exit 1.

  Style text reports with a colored status summary, grouped errors and warnings with counts, and readable paths and messages. Disable colors for pipes and NO_COLOR; preserve JSON output.

  ([#12](https://github.com/hmans/means/pull/12))

## 0.2.0

### Features

- Add opt-in semantic search through the CLI and MCP, with OpenAI embeddings accessed directly or through OpenRouter. Configure the provider, model, and dimensions per collection; defaults use text-embedding-3-small and 512 dimensions. Provider selection supplies the default endpoint and credential variable, with environment overrides available.

  When embeddings are enabled, init writes omitted model and dimensions explicitly into MEANS.md. Explicit values and Markdown body bytes are preserved; frontmatter may be reformatted. CLI JSON mode suppresses embedding progress so errors remain valid JSON.

  Embed each document's title and body together and store vectors in a local JSONL cache. Create/update maintain vectors automatically; delete removes them without an API call. Existing full-text and literal search remain offline and are still available without embeddings.

  Semantic search embeds only the query and ranks current stored vectors by cosine similarity. It skips missing or stale vectors without modifying the cache and reads the cache without waiting for the cache lock. The minimum score defaults to 0.3, configurable through CLI --min-score or MCP min_score from -1 to 1. Apply the threshold before result limits, display scores in semantic search tables, and omit search progress messages.

  Use CLI means embed to backfill or refresh vectors after direct file edits, or means embed --force to clear stored vectors and regenerate every valid document. Refreshes process batches of up to 32 documents, checkpoint each completed batch, and report progress on stderr. Failed runs retain completed batches; ordinary embed resumes from that progress. Refresh and forced rebuilds are CLI-only, with no MCP embed tool.

  ([#10](https://github.com/hmans/means/pull/10))

## 0.1.1

### Fixes

- Include Sweet Release notes in GitHub release drafts. ([#5](https://github.com/hmans/means/pull/5))

## 0.1.0

### Features

- Introduce means, a single Go binary for agentic memory stored as Markdown
  documents with typed YAML frontmatter and collection-local JSON Schemas.

  - Create, read, update, and delete documents with stable IDs and hash-checked writes.
  - Search collections with ranked full-text queries, literal matches, and data filters.
  - Validate schemas and documents, and inspect collection diagnostics.
  - Use structured CLI input and output or a collection-bound stdio MCP server.
  - Read agent onboarding guidance with `means agents`.

  ([#3](https://github.com/hmans/means/pull/3))
