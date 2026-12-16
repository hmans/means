# Using means

This guide covers the file format, detailed workflows, and implementation limits.
`means <command> --help` and `means help <command>` show the same command help,
including nested commands such as `schema set`. Adding `--json` returns the same
description and usage in structured form; command syntax has one shared reference.

Run `means` for help pointers and a command list grouped into documents,
collection management, and help/integrations. `means help` and `means --help` show
the same short introduction. `means help init` covers setup; `means help mcp`
covers MCP integration. Successful initialization points to `means help create`.

`means help agents` serves a concise collection authoring guide embedded in the
installed binary. It covers collection structure, `MEANS.md`, schema and workflow
design, and agent discovery, without requiring a collection or user configuration.
Its JSON uses `command`, `description`, and `usage`, like other help; `description`
contains the same guide as text output. `means agents` is a hidden alias for this
guide. Both agents routes still accept a command to show its canonical help.
The hidden `means help humans` alias shows the overview.

## Upgrading from 0.7 to 0.8

Existing documents and `MEANS.md` files need no migration. If you use 0.6
or earlier, also read the [0.7 upgrade steps](#upgrading-from-06-to-07).

- **Tables.** With `--view`, `list` and `search` now use the view's
  [columns](#table-columns) and prepend the ID if absent. To keep the old
  ID and title layout, pass `--columns @id,@title`. Semantic results still
  include the score. For scripts, use [JSON output](#list-and-search-results).
- **Sorting.** Numeric values such as `2` and `2.0` now match the same
  [schema enum](#sorting) entry. This can change the order of results.
- **Reference checks.** If your schema uses `anyOf`, `oneOf` or `if`, run
  `means doctor --path DIR` again. The set of [references](#document-references)
  can change. Mark the relevant `then` or `else` branch to declare a link.
  A marker in the condition alone does not create one.

## Upgrading from 0.6 to 0.7

Upgrade all CLI installations, MCP servers and applications that use the Go
package before anyone writes to a shared collection with 0.7. Existing documents
need no bulk migration.

1. **Move settings out of `.env`.** Means no longer loads these files. Set
   credentials, endpoint overrides and editor variables in the
   [process environment](#environment-files). Restart MCP servers with the new
   binary and environment.
2. **Check datetime filters.** A leading `@` now selects a document timestamp.
   Use `--after @updated_at=2026-12-01T00:00:00Z` for the document and
   `--after updated_at=2026-12-01T00:00:00Z` for `data.updated_at`. The same
   rule applies to MCP `datetime` and Go `DateTimeFilter.Field`. For an
   application key such as `@due`, use an [expression](#expression-filters)
   such as `--where 'data["@due"] != nil and date(data["@due"]) > now()'`.
3. **Check the collection with `means doctor --path DIR`.** When you start
   editing, keep in mind that even a body-only change rewrites YAML frontmatter.
   Save any YAML comments you need to keep before editing.

Version 0.6 rejects documents with the new [timestamps](#timestamps) and
collections that use [view sorting](#experimental-collection-views). New
documents get both timestamps. Means adds `updated_at` to older documents on
their next change and leaves `created_at` unset.

## Collections

A collection is one directory with a `MEANS.md` configuration file:

```yaml
---
title: Project memory
description: Decisions and facts for this project.
schema:
  type: object
  properties:
    tags:
      type: array
      items:
        type: string
  additionalProperties: false
---
# Working with project memory

Search for existing knowledge before creating a document.
```

The schema validates only document `frontmatter.data`; means owns each document's
`id`, `title`, `created_at`, and `updated_at` (see [Timestamps](#timestamps)). It remains JSON Schema, expressed as YAML. Draft 2020-12 is the
default. Internal references work; external files and remote schemas do not.

The required `schema` field accepts an object or boolean. Optional `title` and
`description` must be strings. Optional `app.views` defines [views](#experimental-collection-views)
for the TUI, CLI and MCP. Embedding settings belong in the machine-local
user config, described below; unknown collection configuration fields are rejected.
Missing or blank title falls back to the directory name; description defaults to
empty. Schema annotations do not define collection identity. The Markdown body
provides self-description and workflow and may be empty. Configuration uses the
same JSON-compatible YAML subset as documents: string keys, exact numbers, no
aliases, merge keys, custom tags, or non-finite numbers. Writes store values
exactly as given or fail: numbers outside the float64 range, such as `1e400`,
are rejected because YAML reads them back as strings. Digits within that range
keep their full precision.

Choose one initialization command. You can start with the example configuration,
supply a complete file or provide a JSON Schema.

```sh
means init --path ./memory
means init --path ./memory --input ./template/MEANS.md --json
means init --path ./memory --input - --json < ./template/MEANS.md
means init --path ./memory --schema ./memory.schema.json --json
means init --path ./memory --schema - --json < ./memory.schema.json
```

The starter includes a directory-derived title, editable guidance, and a schema
accepting optional `tags` while rejecting other application fields.
`--input` preserves a complete file's bytes. `--schema` accepts JSON and writes YAML.
These flags are mutually exclusive. Init JSON returns `path`, `config` (the absolute
MEANS.md path), and `next_steps`. `init` validates configuration and schema before
creating files and never overwrites an existing `MEANS.md`. It also creates `.gitignore` with `.means/`, or
appends that rule while preserving existing content and avoiding duplicates.
The search cache is created only when first used. Use `schema set` to validate a replacement, or edit
the file directly to evolve a collection. Means
loads the selected directory exactly; it does not search parent directories.
Schema edits take effect on the next command or MCP call. Run `doctor` after a
schema change to find existing documents that need attention.

The root `MEANS.md` must be a regular UTF-8 file, not a symlink. It is configuration,
not a document, and is excluded from lists and reads. The server does not load `AGENTS.md`.

Run `means info --path ./memory` to inspect collection identity, schema, and
workflow. `info --json` returns `path`, `title`, `description`, `schema`,
`views`, `instructions`, and `hash`. Instructions contain the exact Markdown body of `MEANS.md`.
The hash is SHA-256 of the complete file, including frontmatter.
Info requires a valid collection configuration and schema.

For agent use, put collection purpose, path, and when-to-use guidance in project
instructions or a discoverable skill, or register the collection with an MCP client.
Write schema-specific rules and workflow in MEANS.md. Creating that file alone does
not make a CLI-based agent discover it; means does not load project instructions.
Verify the intended collection with `info` and check representative data with `doctor`.

### Changing the workflow body

Read `info --json`, edit its `instructions` value, then use `instructions set`:

```sh
means info --path ./memory --json
means instructions set --path ./memory --input instructions.json --json
```

The input file contains the hash from `info` and the complete replacement body:

```json
{"hash":"<hash from info>","instructions":"# Workflow\n\nSearch before creating a note.\n"}
```

Use `--input -` for stdin. An empty instructions string clears the body.
The operation preserves exact frontmatter bytes (including comments and schema)
and file permissions. It requires a valid collection configuration, but does not
validate or change documents. JSON returns `hash`, `title`, `description`, and
`instructions`; the returned hash can be used for the next edit.

The hash covers all of MEANS.md. If the body or frontmatter changes after `info`,
the update fails. Read `info` again and reconcile changes before retrying.
Writes use a same-directory temporary replacement with no lock. Observed changes
reject replacement, but an external write can still race the final check and rename.

MCP provides the same operation as `instructions_set`, with the same JSON input.
MCP `info.instructions` contains the exact body; general tool guidance is returned
separately as `usage`. Current guidance reloads on each call. Restart MCP to
refresh the connection instructions and discovery metadata.

### Changing the schema

Use `schema set` to check a proposed schema against existing documents before
installing it:

```sh
means schema set --path ./memory --input new-schema.json --json
means schema set --path ./memory --input - --force --json < new-schema.json
means doctor --path ./memory --json
```

Input is the JSON Schema itself. Means parses and compiles it with the same
rules as `init`; invalid or unsupported schemas always fail. The command requires
an existing regular `MEANS.md` file. It can replace an invalid or missing schema
when the YAML and other configuration fields are valid. Malformed YAML or invalid
identity fields require direct editing.
It checks visible documents against the proposal, excluding nested collections.
This tests existing data, not abstract compatibility with the old schema or
future callers. A stricter schema can pass on an empty collection.

By default, data violations, malformed envelopes, and duplicate IDs prevent
installation. The command exits 1 and reports IDs, paths, and errors on stderr;
the schema stays unchanged. `--force` allows these document diagnostics and
installs the schema, returning exit 0 with the diagnostics on stdout. It never
bypasses schema validation or filesystem errors. JSON results include `installed`,
`healthy`, `checked`, and `diagnostics`; rejected compatibility checks also have
an `error` field. Other errors use the usual `{"error":"..."}` format.

Only the embedded schema changes. It is serialized as YAML with exact numbers.
Other configuration values, exact Markdown body bytes, and file permission bits
are preserved. Frontmatter formatting may change. Installation uses a same-directory
temporary replacement. There are no locks: concurrent document edits can invalidate
the check, and configuration edits can race replacement. Observed changes to any
part of MEANS.md abort installation.

After a forced change, the agent or user migrates documents: read each affected
ID, patch its data using the returned hash, and run `doctor` again. Reads and
searches remain available for schema-invalid data; each update must leave the
whole document valid. For staged migrations, first accept both old and new
forms, migrate documents, then tighten the schema. Means does not rewrite data
automatically. MCP calls load the new schema; restart MCP to refresh advertised
collection metadata. MCP provides the same operation through `schema_set`:

```json
{"schema":{"type":"object","required":["status"]},"force":false}
```

Pass a schema object or boolean, not a JSON string. `force` defaults to false.
Rejected compatibility checks return a tool error with structured diagnostics;
forced installations return success with those diagnostics. Error responses
retain explanatory text. Schema numbers retain
their precision when stored as YAML. A running server can repair an invalid or
missing embedded schema in otherwise valid configuration; malformed YAML needs
a direct edit. Starting a server requires valid configuration.

### Document references

Mark schema locations that hold IDs of other documents in the same collection
with the `x-means-ref` keyword. Define it once and reuse it with `$ref`:

```yaml
schema:
  type: object
  $defs:
    docId:
      type: string
      x-means-ref: true
  properties:
    parent: { $ref: "#/$defs/docId" }
    blocked_by:
      type: array
      items: { $ref: "#/$defs/docId" }
```

The value must be a boolean; `false` has no effect. Every create and update
rejects marked values that are not document ID strings. `doctor` (and therefore
`schema set`) reports marked IDs that name no document in this collection, with
the referencing document and a JSON Pointer under `data`, such as
`/blocked_by/1`. Writes do not check that the target exists, and deleting a
document can leave references to it. Run `doctor` to find them. Means never
rewrites or deletes references. Other JSON Schema tools ignore the keyword.

With `anyOf`, only matching branches contribute references. If a plain string
branch and a branch marked with `x-means-ref` both match, the value is a
reference. Branch order does not matter. With `oneOf`, exactly one branch
must match for its references to count.

An `if` condition only selects a branch. A marker inside the condition does
not create a link. Put `x-means-ref` in `then` or `else` to create a link
when the corresponding branch applies. If several matching branches mark
the same field, means reports it once.

#### Inspect links before deleting a document

Use `means refs <id>` to see which documents a change might affect. Try this
example from the repository root.

```sh
means refs wmayv --path ./issues
means refs wmayv --path ./issues --json
```

- **Outgoing** rows show the targets of fields in the selected document.
- **Incoming** rows show the documents that refer to the selected ID.
- **Field** is a JSON Pointer relative to the source document's `data`.
  For example, `/blocked_by/0` means the first item in `blocked_by`.

The CLI JSON response and MCP `refs` tool return the requested `id`, `outgoing`,
`incoming` and `diagnostics`. Links contain `field`, `id` and `title`. If a target
is missing, malformed or ambiguous, the outgoing link keeps its ID and has
`unresolved: true` in place of a title. Check diagnostics for malformed files
and duplicate IDs before relying on the backlinks. The requested ID itself
must resolve to one readable document.

`doctor` reports a missing target only if no file supplies its ID. If multiple
files supply the ID or a file has a readable ID but a malformed envelope,
`doctor` reports the file problems and `refs` marks the link as unresolved.

The scan runs offline. References cannot point into nested collections or
other collections. Means ignores Markdown links and shows only direct references.
Each array position is a separate link. Positions follow array order, so
`/blocked_by/2` comes before `/blocked_by/10`. A self-reference appears in both directions.
No links gives two empty arrays. Deletion requires the usual content hash
and leaves incoming references untouched.

### Subdirectories and collection boundaries

Use the filename `MEANS.md` as written. Means uses ordinary filesystem lookup;
case sensitivity depends on the filesystem. It does not search for other case
variants. Neither `schema.json` nor the former `means.schema.json` marks a collection.

Ordinary subdirectories belong to the selected collection. A subdirectory with
its own `MEANS.md` starts a separate collection: all document operations stop
at that directory, including list, search, doctor, ID lookup, updates, deletion, and ID
allocation. The presence of the configuration path establishes the boundary, even if
the configuration is invalid, a directory, or a broken symlink.

For example, with `foo/MEANS.md` and `foo/bar/MEANS.md`, `--path foo`
excludes everything under `foo/bar`. Use `--path foo/bar` to work with that
collection. IDs are unique within each collection; parent and child collections
can reuse an ID. Schemas and `MEANS.md` guidance do not inherit from parents.

Adding or removing a nested `MEANS.md` changes which collection owns that
subtree on the next operation. Moving a document across a collection boundary
changes the schema that applies to it and can introduce an ID collision in the
destination. Moving it within one collection preserves its identity.

## Documents

For a document with empty application data, supply a title and optional body file:

```sh
means create --path ./memory --title "Deployment notes" --body-file notes.md
printf 'Notes\n' | means create --path ./memory --title "Notes" --body-file -
```

The schema must accept `{}` as application data. The body defaults to empty.
To supply application fields, pass a JSON envelope from a file or stdin instead;
`--input` cannot be combined with `--title` or `--body-file`:

```sh
means create --path ./memory --input - --json <<'JSON'
{
  "frontmatter": {
    "title": "Use Go for means",
    "data": {"tags": ["decision"]}
  },
  "body": "We chose Go for single-binary distribution.\n"
}
JSON
```

The stored file is ordinary Markdown:

```markdown
---
id: k7m4p
title: Use Go for means
data:
  tags:
    - decision
---
We chose Go for single-binary distribution.
```

Means generates a random five-character ID and writes an
`<id>-<title-slug>.md` filename. Clients use the stored ID, not the filename.
Renames and moves into visible subdirectories preserve identity; title updates
leave filenames alone. Discovery ignores hidden paths and symlinks. Direct edits
can introduce duplicate IDs; reads, updates, and deletions reject ambiguous IDs, while
lists report each affected file. Creation checks for collisions and reserves a
candidate ID temporarily so concurrent means creators cannot allocate it twice.

On creation, `title` is required, omitted `data` defaults to `{}`, and omitted
`body` defaults to an empty string. Explicit `null` is invalid for either.
Application fields belong under `data`, including fields named `id` or `title`.
Creation and updates validate the data against the current schema. Reads and
lists check the means envelope but allow schema-invalid application data to be
retrieved after schema changes.

Creation is not idempotent: retrying a successful call creates another document.

### Timestamps

Means records when documents are created and changed:

```yaml
---
created_at: "2026-11-22T10:00:00Z"
data: {}
id: re2j2
title: Add a set command
updated_at: "2026-11-22T12:30:00Z"
---
```

- `created_at` is set once on creation and never changes.
- `updated_at` is set on creation and bumped by every write that changes the
  document: `update`, `set`, `append`, `edit`, and MCP equivalents. A write that
  changes nothing leaves the file untouched. Because the frontmatter changes,
  body-only writes re-encode it as YAML (comments and formatting are not kept);
  the body is stored exactly.
- Values are RFC 3339 timestamps in UTC with second precision. Hand-edited
  values with other offsets are accepted; sorting compares instants.
- Clients cannot set them: create and update input containing either field
  fails, and `edit` ignores edited values.
- Documents written before means maintained timestamps may lack them. Means
  never invents a creation time; such documents gain `updated_at` on their next
  write. Direct edits outside means do not bump `updated_at`.
- Use them in `--where` and views (`created_at != nil and date(created_at) >
  now() - duration("168h")`), as `--sort` keys (`--sort -@updated_at`), and as
  view columns. Use `@created_at` and `@updated_at` with datetime flags.

Older means versions reject these fields as unknown frontmatter.

## Interactive browser

Run `means tui --path ./issues` to browse a collection in your terminal. The browser
is read-only and shows all valid documents in filename order. Single-row Search,
Filter, and optional Views buttons sit above the search field and framed document and
preview panes. Idle buttons have a subdued fill; active controls use the accent
color. Labels precede dimmed keyboard shortcuts. Clear appears in the top button
row when a search or data filter is active. Search alone adds no status row.
View, Diagnostics, Back, and Quit
are clickable footer controls.
The selected row is highlighted, the focused pane has an accent border, and pane
footers show the visible range. Wide terminals show both panes side by side;
below 90 columns, the View button or Tab switches panes. The preview includes
syntax-highlighted YAML application data in a separate Data panel above the
Content panel. Data starts at one third of the preview height and Content uses
the rest. Each panel scrolls separately. Drag their separator or adjacent borders
to change the split; the chosen proportion stays in effect for the session,
including after a terminal resize. Each panel keeps at least one content row.
Very short preview areas show only the focused panel.
The ID is at the upper right beside the wrapping title in the Content panel.
Body text has no extra outer margin. Wrapped list items currently follow Glamour's
default alignment. Smaller terminals use compact toolbar labels;
below 32 columns or 12 rows, resize the terminal to browse.

In terminals that support mouse reporting, click toolbar buttons or the search
field, click a document to select it, and click Data or Content to focus it. Hovered
documents have a subtle gray background; the selected document has a blue background.
The empty data-filter row is hidden. The wheel
scrolls the pane under the pointer without changing the selected document or
keyboard focus. Drag the gap or adjacent borders between the document list and
preview to resize the panes. Each pane stays at least 32 columns wide; the chosen
list width is kept for the session, including after a terminal resize.
Click a filter field and then a value to apply it; the first value
removes that field's filter. The wheel also scrolls filter choices and diagnostics.
Clicking a document or another toolbar action while searching keeps the live query;
Back restores the previous query. Browsing actions remain available from the keyboard.

| Key | Action |
| --- | --- |
| Up/Down | Select a document, or scroll the focused panel |
| Tab or Enter | Cycle focus through Documents, Data, and Content |
| Shift+Tab | Cycle focus backwards |
| Page Up/Page Down, Home/End | Move within the focused list or panel |
| / | Filter title/body text immediately while typing; Enter keeps the search |
| f | Choose a top-level data field, then a schema or stored value |
| l | Show outgoing links and incoming backlinks for the selected document |
| v | Choose a collection-defined view (type to find, Enter to select) |
| x | Clear all data filters and the text search |
| r | Reload documents and collection configuration from disk |
| d | Open or close diagnostics; Up/Down scrolls them |
| Esc | Cancel input, close a picker, go back one linked document, or leave the active view |
| q | Quit outside search and pickers |
| Ctrl+C or Ctrl+D | Quit immediately |

Press `l` (lowercase L) or click **Links** to open a searchable list of
[direct references](#inspect-links-before-deleting-a-document). Each row shows
the direction, the other document's ID, the source field and the other title
when available. Type to filter the rows. Unresolved targets stay visible and
cannot be opened. The picker uses the same offline scan as `means refs`.

Press Enter or click a link to read the document, even if it is outside your
current view or filters. Tab switches between Data and Content. Press `l`
again to follow another link. Esc closes the picker or goes back one step.
Returning to the list restores your selection, filters, search and view.
Starting a new search, changing filters or views, or opening diagnostics
leaves linked previews.

The field picker includes the schema's direct top-level `properties`, even in an
empty collection, plus fields found in stored documents. Property `title` and
`description` annotations supply labels and guidance. The value picker shows
`enum` choices in schema order, or a `const` value, followed by additional stored
values in sorted order. Additional values are marked `(stored)` when the schema
supplies choices. It uses all valid documents, including those outside the current
results. Data filters use the same loaded snapshot as choices and counts.
Filesystem notifications and Refresh load external changes. Ordinary string labels appear
without quotes. JSON notation is retained
for other types and ambiguous strings such as `"true"`, `"42"`, or `"null"`, as
well as empty strings and strings with significant whitespace. Select
the first value option to remove that field's filter. Filters on different fields
combine with AND. Scalar filters use the same matching rules as `list` and
`search`, including partial object matches and distinguishing missing fields from null.
For arrays, the picker offers deduplicated individual items rather than complete
combinations. Selecting `cli` for `tags` matches any document whose tags contain
that item, regardless of order or other tags. The summary shows `tags contains cli`.
String items display a document count, such as `cli (15)`, across all valid documents
in the loaded collection, independent of active filters. Repeated strings within
one array count once. Unused schema choices show zero, and refresh updates the counts.
Type-ahead searches item labels, not their displayed counts.
Select one item per field; selecting another replaces it. Empty arrays and missing
fields do not match. Item matching uses exact JSON equality, including types and
complete objects or nested arrays. If a field also stores scalar values, those
choices are marked `(value)` and use ordinary field equality. CLI and MCP exact
array filters retain their existing whole-array behavior.
Existing data that no longer matches the schema remains readable and filterable.
Both picker steps support immediate, case-insensitive type-ahead over their labels:
type a field name or title, then type a value to narrow its choices. Paste works too.
Use arrow keys or Page Up/Page Down to navigate, Enter or a click to choose,
Backspace to edit, and Ctrl+U to clear the picker query. Letters including `j`, `k`,
and `q` are text in the picker; Ctrl+C, Ctrl+D, or the Quit footer control still exits.
Each new picker step starts with an empty query. Esc cancels the picker without
applying its highlighted choice. Picker searches do not change the document text
search or data filters until a value is chosen. Refresh preserves the picker query.
Refresh reloads schema hints as well as documents. This first version reads direct
property definitions; it does not derive choices through `$ref`, schema composition,
conditions, numeric ranges, or string patterns. Direct `items.enum` and `items.const`
supply array item choices even before those items are stored. Whole-array enum/const
values also supply their individual items. Other open-ended fields use observed values.

Text search is a case-insensitive literal match against the loaded title and body.
Typing, pasting, Backspace, and Ctrl+U (clear input) update the list immediately,
within the active data filters. Search does not rescan files per keystroke; `r`
refreshes the snapshot from disk. Enter keeps the search and returns to navigation;
Esc restores the search that was active when `/` was pressed.

Malformed documents and duplicate IDs are excluded and reported in diagnostics,
even when filters yield no results. Normal collection boundaries apply. The
browser loads document bodies into memory without a limit; it is intended for
collections that fit in memory. While the browser is open, a filesystem watcher
refreshes the collection after 200 ms without further change events. Added,
changed, removed, and renamed files, schema changes, diagnostics, and nested
collection boundaries update automatically. Write bursts share one refresh;
changes during a scan queue a follow-up. Directories are watched to support atomic
editor saves. Hidden paths and nested collection contents are ignored. Watches
are closed when the TUI exits; no daemon is installed. Press `r` to check immediately.

Background checks do not block typing. Search input, filters, picker input and
selection, and document selection are retained where possible. The selected
document's Content and Data panes update after external edits, including while
you type or resize the terminal during a collection view refresh. Scroll positions
are retained and clamped to the available content. Unchanged snapshots leave the
preview alone. A failed collection load keeps the last usable snapshot, shows the
error, and retries on the next filesystem change or manual refresh. Watcher errors
are shown; filesystems without notification support may require manual refresh.
Individual malformed files follow the usual
diagnostics rules and are excluded until repaired. There is no editing UI or
action execution.

Both input and output must be terminals. `NO_COLOR` disables content styling;
terminal controls are still required for navigation. `tui --json` returns an error;
JSON help remains available through `tui --help --json`. Use `list` or `search` for
pipes and structured output. Browsing stays offline and does not build a search
index or request embeddings. Collection startup follows the normal user-config
loading and bootstrap rules.

### Experimental collection views

Add an optional `app.views` block to the frontmatter of `MEANS.md` to define TUI
views without writing Go. Keep the existing `schema` and workflow body in that
same file. Collection commands and MCP validate the app structure; the TUI,
`list`/`search --view`, and MCP `view` compile and evaluate filters. This
prototype format may change as the app model evolves.

```yaml
app:
  views:
    - title: Open bugs
      filter: data.type == "bug" and data.status in ["todo", "in_progress"]
      columns: [title, data.priority]

    - title: CLI work
      filter: '"cli" in (data.tags ?? [])'
      columns: [title, data.status]

    - title: Recently created
      filter: created_at != nil and date(created_at) > now() - duration("168h")
      sort: [-created_at]
      columns: [title, created_at]
```

Click **Views** or press `v`, type a view name, and press Enter or click to select.
The dropdown opens below the toolbar button while documents remain visible.
The active view has a check mark. Arrow keys and the mouse wheel navigate the
menu; Escape or clicking outside dismisses it without changing the view.
The browser starts in **All documents**; select that entry to leave a custom view.
Search and metadata filters combine with the view. Clear removes those extra
filters, keeping the view. The active view name is the document pane title.
Columns appear in their configured order, with extra space for titles; narrow
columns truncate their displayed text. The preview still shows the full document.
The issues collection includes example views in `issues/MEANS.md` to edit and try.

Filters use [Expr](https://expr-lang.org/docs/language-definition) and must return
a boolean; `list`/`search --where` and MCP `where` share this environment
(see [Expression filters](#expression-filters)). Available variables are `id`, `title`, `created_at`, `updated_at`, `body`, and
`data`; missing timestamps and data keys evaluate to `nil`. Guard optional dates as shown above and use `?? []` for
optional arrays. `now()` returns one shared instant per view evaluation. Relative
dates are reevaluated when the view is selected, filters change, or the collection
refreshes; time passing alone does not trigger a refresh. Date strings must be
accepted by Expr's `date()` function. No shell commands or document writes are exposed.

Optional `sort` uses the same keys as [sorting](#sorting), for example
`sort: [-data.priority, created_at]`. The TUI, CLI and MCP apply them in order.
An explicit nonempty `--sort` or MCP `sort` replaces the entire view order.
Omit `sort` or use `[]` to keep the usual order. Invalid or duplicate keys
prevent the collection from loading.

Omitted filters match all documents. The TUI defaults to `[title]` when columns are omitted.
Columns accept `id`, `title`, `created_at`, `updated_at`, or `data.FIELD` for a direct data key, with missing
or null values shown as a dash. View names must be unique; **All documents** is
reserved. The prototype accepts up to 32 views and six columns per view, limits
the JSON-encoded `app` object to 64 KiB, and rejects unknown configuration keys.

Config edits reload through the filesystem watcher. Invalid YAML or app structure
shows an error and retains the previous snapshot and app; fix the file to recover.
Invalid filter expressions disable only their own views, which are marked invalid
in the dropdown and explained in Diagnostics. All documents and valid views remain
usable. If the selected view becomes invalid, the browser returns to All documents.
Compiled expressions are reused until app configuration changes.

View evaluation runs in the background while navigation and typing remain available.
The previous results remain visible with an Updating view indicator until evaluation
finishes. Results superseded by another view, metadata filter, or snapshot are
discarded; superseded work stops between documents. The latest text search is
applied when results arrive. Removing `app` or the selected view returns to All documents. Runtime errors,
such as malformed dates, exclude the affected documents from that view and appear
in Diagnostics. Expr receives integers as signed 64-bit values and fractional or
exponent-form numbers as float64; oversized integer literals in document data are
reported as errors. Existing metadata filters retain their exact JSON semantics.
Schema replacement preserves `app` and the workflow body. If you used the earlier
`MEANS.app.yaml` prototype, move its `views` block under `app` in `MEANS.md` and
remove the separate file; it is no longer read.

#### Views from the CLI and MCP

`list` and `search` accept `--view TITLE` (MCP `view`) to apply a view's filter
outside the TUI. Titles match exactly; an unknown title fails and lists the
configured views. `info --json` and MCP `info` return `views` (title, filter,
sort, columns) for discovery.

```sh
means list --path ./issues --view "Open work" --sort -priority
means search timeout --path ./issues --view "Open bugs" --json
```

The view filter is ANDed with `--where`, `--filter`, datetime flags, and the text
query before sorting, offset, limit, and `has_more`, in every search mode. It
follows [`--where`](#expression-filters) rules, not the TUI's: an invalid filter
or a runtime error on any candidate fails the whole call instead of disabling the
view or skipping the document. Omit `--view` to see **All documents**.

#### Table columns

The CLI uses the selected view's `columns` in order. If the view omits `id`,
the CLI adds it at the start so you can use the ID with `show`, `set` or `refs`.
Without a view or with empty columns, tables show ID and title.

Use `--columns` to replace the entire selection, including the ID. Separate
fields with commas or repeat the flag. Quote the list if it contains spaces,
as in `--columns "@title, status"`.

```sh
means list --path ./issues --view "Open work" --columns @id,@title,status,priority
means search schema --path ./issues --columns @title --columns status,@updated_at
```

Use `@id`, `@title`, `@created_at` and `@updated_at` for document fields.
Bare names select data fields. See [field names across interfaces](#field-names-across-interfaces)
for nested fields and view columns.

Missing and null values appear as `—`. Arrays and objects use compact JSON.
Semantic searches keep the score after a leading ID or before the first column.
Column selection affects only text tables. CLI JSON and MCP document results
retain the full metadata.

## Finding and updating documents

```sh
means list --path ./memory --limit 0 --json
means search decision --path ./memory --json
means search --path ./memory --filter 'tags=["decision"]' --json
means show <id> --path ./memory --json
means show <id> --path ./memory
```

### List and search results

Choose the result you need. CLI JSON and MCP structured results use the same
fields. Check `diagnostics` in every mode for files excluded from the results.

| Result | CLI with `--json` | MCP option | Response fields |
| --- | --- | --- | --- |
| [Documents](#document-output) | Default | Default | `documents`, `diagnostics`, `has_more` |
| [Total](#counting-matches) | `--count` | `"count": true` | `count`, `diagnostics` |
| [Total and groups](#grouping-matches) | `--group-by status` | `"group_by": "data.status"` | `count`, `groups`, `diagnostics` |

Only document results have pages. Counts and groups cover all matches, even
when you pass `--limit` or use `--offset` with `list`.

### Counting matches

Use `--count` to count matching documents without fetching a page of results.

```sh
means list --path ./issues --view "Open work" --count
means search schema --path ./issues --filter type=feature --count --json
```

Each document counts once, even if a word occurs several times. The count
includes all matches after filters and the semantic score threshold. A valid
`--limit` or list `--offset` does not change it. Semantic counts still require
embeddings and can send the query to the provider.

Text mode prints one integer on stdout and sends file diagnostics to stderr.
Zero matches succeed. Malformed files and duplicate IDs are excluded.
With `--json`, the result contains only `count` and `diagnostics`, for example
`{"count":0,"diagnostics":[]}`. MCP `list` and `search` return the same fields
when you pass `"count": true`. Check diagnostics before relying on the total.

### Grouping matches

Use `--group-by` on `list` or `search` to count documents by one field.
It implies `--count`. All filters and the semantic score threshold apply
before grouping. The total and groups cover every match, regardless of
`--limit` or `--offset`.

```sh
means list --path ./issues --view "Open work" --group-by priority
means search schema --path ./issues --group-by status --json
```

Use a data path such as `owner.name` or a document field such as `@title`.
Groups use ascending [field order](#sorting), including schema enum order.
Document sorting and view columns do not change the groups. Use one field
without a direction prefix.

Each document contributes to one group. Missing fields and explicit nulls
share the last group, shown as `null`. Strings, numbers and booleans stay
distinct. Equal numbers such as `1` and `1.0` share a group and match the same
enum entry when sorting. Groups use the enum's spelling if available. Otherwise,
they use the shortest matching JSON representation in the results, with byte
order breaking ties.

For `@created_at` and `@updated_at`, groups use the stored timestamp string.
Different offsets produce separate groups even when they represent the same
instant. Sorting compares the instants.

Arrays and objects count as whole values. Array order matters and object key order
does not. A tags array therefore groups documents by the complete tag list.

Text shows a value and count table followed by file diagnostics. JSON adds
a `groups` array to the count result. Each entry has a typed `value` and an
integer `count`. No matches returns `{"count":0,"groups":[],"diagnostics":[]}`
if all files are valid. MCP `list` and `search` accept `group_by` with a
frontmatter path such as `data.status` or `title`.

### Document output

By default, `list` and `search` show [tables](#table-columns) followed
by diagnostics and limit notices. Tables wrap to the terminal width (80 columns
when piped). Piped output and `NO_COLOR` disable terminal styling. Use `--json`
for complete metadata and search excerpts.
Add `--with-body` to `list --json` or `search --json` to include each document's
Markdown body. Empty bodies appear as `"body": ""`; diagnostic entries have no
body. The flag requires `--json` and does not add hashes or change limits or order.

`show <id>` prints the title, ID, and Markdown-rendered body, including styled
headings, accented bullet markers, and code blocks. Prose wraps to at most 80
columns, shrinking to fit narrower terminals. `show --json` returns the same document and
content hash as `read --json`. Use `show --raw` for the exact source,
including YAML frontmatter; `--raw` and `--json` are exclusive. The hidden `read`
compatibility command keeps its exact-source default and existing JSON behavior.
Neither command enforces the current application data
schema, so documents remain readable after schema changes.

In document mode, `list --json` and `search --json` return `documents`,
`diagnostics` and `has_more`.
Documents contain IDs and frontmatter; bodies require `--with-body`, and hashes
are omitted. The default limit is 20 valid documents. On `list`, `--offset N`
skips N valid matches before the limit. The default offset is 0. Use
`--limit 0` to return all remaining matches. Both values must be zero or greater. For example,
`means list --offset 20 --limit 20 --json` returns the second page of 20 documents.
`has_more` indicates valid matches after the returned page. An offset at or past
the end returns an empty documents array with `has_more: false`.
List accepts the same exact-data, datetime, and `--where` filters as search, combined with AND
before the offset and limit. For example, `means list --filter status=todo` selects open work.
List uses filename order unless the view or `--sort` specifies an order (see [Sorting](#sorting)) and
performs no text indexing or embedding API calls.
Malformed documents and every duplicate occurrence are excluded from documents
and reported in diagnostics with ID, path, and error, regardless of offset or limit.
MCP `list` accepts the same `offset` and `limit` values, plus `datetime`, `where`,
`view` and `sort`. Each call scans the current files. Changes between calls can shift
documents between pages.

`search` uses full-text ranking by default. All
query terms must occur, in any order, across the title and body. Title matches
receive a boost. Equal scores sort by stored ID. Queries use lowercase Unicode
tokens with no stemming, stop-word removal, or query-language operators.
For example, `search "deployment timeout"` finds "timeout during deployment".
A nonempty query with no tokens matches nothing. An omitted query or empty string
uses data-only search; without filters, all valid documents are eligible.

Use `search "deployment timeout" --literal` for the original case-insensitive
substring search. Literal searches and searches with no query default to filename order.
Repeated `--filter KEY=VALUE` flags combine with AND and apply before the result
limit. JSON numbers retain their precision, objects match recursively, and arrays
must match in full.
In JSON document results, each hit has `id` and `frontmatter`. Text matches
also have a `match` object with `field` (`title` or `body`) and `excerpt`. Data-only results omit `match`.
Bodies require `--with-body`, and hashes are omitted. The default limit is 20;
0 returns all matches, and negative limits fail. No matches returns an empty
`documents` array. Search exits 0 even with diagnostics; invalid arguments or
collection-level failures exit 1 with an error on stderr.
Full-text excerpts prefer the title or body passage containing the most distinct
query terms. Repeated copies of one term do not outweigh several different terms.
Ties prefer the title, then the earliest passage. Passages contain at most 180
Unicode characters plus ellipses; whitespace is collapsed. One excerpt cannot
always show terms that occur in different fields or far apart. Literal-mode
excerpts retain their original behavior.
Datetime fields are stored as strings. A schema can describe them with
`type: string` and `format: date-time`; search does not require this annotation.
Use RFC 3339 timestamps with an explicit timezone, such as
`2026-10-26T09:00:00Z` or `2026-10-26T10:00:00+01:00`. These represent the same
instant. Quoted and unquoted YAML timestamps retain their string values.

```sh
means search --path ./memory \
  --on-or-after created_at=2026-10-01T00:00:00Z \
  --before created_at=2026-11-01T00:00:00Z --json
```

`--before` and `--after` exclude the boundary; `--on-or-before` and
`--on-or-after` include it. All four accept repeatable `KEY=TIMESTAMP` arguments.
Use `@created_at` or `@updated_at` for document timestamps. For example,
`means list --after @updated_at=2026-10-01T00:00:00Z` skips documents without
an update time. Other keys address literal fields directly under `data`.
Thus `created_at` in the example above selects `data.created_at`. A leading `@` is
reserved for document timestamps. Use `--where` with bracket notation such
as `data["@due"]` for application keys that start with `@`. Datetime
comparisons combine with each other and `--filter` using AND, before limits and
`has_more`, in data-only, literal, full-text, and semantic searches. Ordinary
`--filter` still compares exact string values, without timezone normalization.

Timestamps support up to nine fractional second digits. Date-only values,
timezone-free values, leap seconds, and longer fractions are unsupported.
Invalid filter timestamps fail the request. Missing, non-string, and invalid
document timestamps do not match; they do not introduce additional diagnostics.
Search does not rewrite or normalize stored values.

MCP `list` and `search` expose the same comparisons through `datetime`:

```json
{"datetime":[{"field":"created_at","op":"on_or_after","value":"2026-10-01T00:00:00Z"},{"field":"created_at","op":"before","value":"2026-11-01T00:00:00Z"}]}
```

Supported operators are `before`, `after`, `on_or_before`, and `on_or_after`.
Each comparison requires `field`, `op`, and `value`.

### Expression filters

To reuse a filter defined in `MEANS.md`, see [views from the CLI and MCP](#views-from-the-cli-and-mcp).
`--where` on `list` and `search`, and the MCP `where` field on `list` and
`search`, accept an [Expr](https://expr-lang.org/docs/language-definition)
boolean expression. It uses the same language and environment as
[collection views](#experimental-collection-views): `id`, `title`, `created_at`,
`updated_at`, `body`, and `data` variables, plus `now()`. Missing timestamps
(legacy documents) and data keys evaluate to `nil`.

```sh
means list --path ./issues --where 'data.status in ["todo", "in_progress"]'
means search timeout --where 'data.priority in ["high", "urgent"] and not ("tui" in (data.tags ?? []))'
means search --where 'created_at != nil and date(created_at) > now() - duration("168h")'
```

```json
{"where":"data.type == \"bug\" and data.status != \"done\"","limit":0}
```

The expression combines with `--filter`, datetime flags, and the text query using
AND, before offset, limit, score threshold, and `has_more`, in every search mode.
`now()` is one instant per call. Integers are signed 64-bit values; fractional or
exponent-form numbers are float64; oversized integers are errors. Exact
`--filter` matching keeps its JSON semantics.

Where is strict: a compile error, a runtime error on any candidate document
(such as `date()` on a malformed string), or a non-boolean result fails the whole
call and names the document. Guard optional fields with `!= nil` or `??`.
Malformed and duplicate documents are never evaluated; they stay in diagnostics.
Expressions cannot run commands or write documents. Datetime flags remain
supported; `date()` comparisons in `--where` cover the same cases but parse more
formats and fail on invalid values instead of skipping them.

### Field names across interfaces

Use the same field names for CLI `--sort`, [`--columns`](#table-columns) and
[`--group-by`](#grouping-matches). A bare name selects application data.
A leading `@` selects a document field and is reserved in these flags.
Use frontmatter paths for view `sort`, MCP `sort` and `group_by`, and Go
`Sort` and `GroupBy`.

| Field | CLI | Frontmatter path | View `columns` |
| --- | --- | --- | --- |
| Document ID or title | `@id`, `@title` | `id`, `title` | `id`, `title` |
| Document timestamps | `@created_at`, `@updated_at` | `created_at`, `updated_at` | `created_at`, `updated_at` |
| Application field | `status` | `data.status` | `data.status` |
| Application field named title | `title` | `data.title` | `data.title` |
| Nested field | `owner.name` | `data.owner.name` | Direct keys only |

A view column named `data.owner.name` reads the literal key `owner.name`
under `data`. Use `--columns owner.name` to show the nested value instead.
Exact and datetime filters also treat dots literally.

### Sorting

Use the [field names for your interface](#field-names-across-interfaces).
Document timestamps sort by instant. Prefix a key with
`-` to sort descending. Later keys break ties. Separate CLI keys with commas
or repeat the flag.

```sh
means list --path ./issues --sort status,-@updated_at
means search timeout --sort -@created_at --limit 5
```

```json
{"sort":["data.status","-updated_at"],"limit":0}
```

- Sorting happens after all filters and the semantic `min_score` threshold, and
  before `offset`, `limit`, and `has_more`.
- Missing fields, `null`, and paths through non-objects sort last in either direction.
- Mixed types order booleans (false first), numbers (compared exactly), strings
  (Unicode code points, case-sensitive), arrays, then objects. Descending reverses
  this order. Two arrays, or two objects, compare as equal.
- Remaining ties fall back to the mode's own order: relevance (then ID) for
  full-text and semantic search, and ID for list, literal, and data-only search.
  Results are deterministic.
- In full-text and semantic search, sort replaces relevance ordering. Semantic
  hits keep their `score`.
- A `data` field whose schema declares an `enum` sorts by enum position, so
  `enum: [low, normal, high, urgent]` makes `--sort -priority` put `urgent`
  first. Values outside the enum follow the declared values in both directions.
  They sort among themselves in the requested direction, using the type order
  above. Missing and null values come last. Means finds the enum through
  `properties` and local `$ref` pointers; fields described only through
  `allOf`, `anyOf`, `oneOf`, or conditionals sort literally. Declare enums from
  lowest to highest to make ascending order meaningful.
- Invalid, empty, or duplicate keys fail the request.

Malformed documents and every occurrence of duplicate IDs are excluded and reported
as diagnostics, regardless of query, filter, or limit. Schema-invalid data remains
searchable. MCP offers the same behavior with the optional `literal` boolean.

### Search cache

Each collection stores a disposable Bleve index in `.means/search/`, for example
`issues/.means/search/`. Every full-text search scans and hashes the visible
documents, then updates changed index entries and removes absent or invalid ones.
Content hashes detect changes even when file size and timestamps stay the same.
Renames, deletions, and changes to nested collection boundaries are reflected in
the next search. Nested collections keep independent caches. Source documents
and schemas remain authoritative; create, update, and delete need no cache writes.

Full-text search also keeps parsed metadata in `.means/documents.jsonl`. Each
record contains a relative path, SHA-256 content hash, frontmatter, and the byte
offset where the body starts. Unchanged files reuse their parsed frontmatter;
bodies come from the source files. Every file is still read and hashed. Invalid
documents are parsed again so diagnostics stay current. Application data is not
validated against the schema during search.

The JSONL file starts with a format version and a checksum of the remaining
records. Missing, corrupt, truncated, or obsolete files are rebuilt. Refreshes
use a temporary file and atomic replacement under the search lock; unchanged
records skip both JSON encoding and writing. This is a disposable internal format, not an
interchange contract. Removing `.means/documents.jsonl` while no search is running
forces metadata to be parsed again. Other commands, including literal and
data-only searches, continue to read documents directly.

Search acquires `.means/search.lock`, opens and refreshes the index, queries it,
then closes it and releases the lock. Concurrent searches wait at most five
seconds before failing. OS locks are released when a process exits. MCP uses this
same per-call lifecycle. There is no background watcher or daemon. External editors
do not take the lock: results reflect files observed during the scan, not an atomic
filesystem snapshot. Concurrent edits may appear on the next search.

Missing indexes, obsolete index formats, and indexes that cannot be opened are
rebuilt. Permission failures and symlinked cache paths produce errors. To force
a rebuild, remove `.means/search/` while no search is running. Do not remove the
lock file while searches are active. Full-text search needs a writable cache;
literal and data-only searches use direct scans and create no cache. For older
collections, add `.means/` to their `.gitignore` manually.

### Opt-in semantic search

Embedding settings belong to the machine running Means, not the collection.
On the first collection command or MCP startup, Means creates
`$XDG_CONFIG_HOME/means/config.yaml`, defaulting to `~/.config/means/config.yaml`.
`XDG_CONFIG_HOME` must be absolute. The starter contains a commented example;
embeddings remain disabled until you edit it manually. There is no setup command.
Existing files, including empty or malformed ones, are never overwritten. Concurrent
first runs publish a complete file without replacing one another. The starter
file has mode 0600 and newly created configuration directories have mode 0700.

If a missing file cannot be created, Means continues with embeddings disabled.
Successful CLI commands report a warning on stderr (a JSON warning object with
`--json`); failed commands retain a single structured error. MCP reports bootstrap
warnings on stderr after successful startup, never on protocol stdout. Existing
unreadable or invalid configs fail commands/startup instead of silently changing
behavior; CLI help and version remain available to aid recovery.
Bare invocation, all help forms, and version do not read or create this file.

The user config is plain YAML, with an optional `embeddings` field. Unknown or
duplicate fields, multiple YAML documents, aliases, merge keys, and custom tags
are rejected. Empty/comment-only files and `{}` disable embeddings. Add:

```yaml
embeddings:
  provider: openrouter
```

The provider is required; an empty object is invalid. Omit `embeddings` or set it
to `false` to disable embedding operations. Providers supply these defaults:

| Provider | Model | Endpoint | Credential |
| --- | --- | --- | --- |
| `openai` | `text-embedding-3-small` | `https://api.openai.com/v1` | `OPENAI_API_KEY` |
| `openrouter` | `openai/text-embedding-3-small` | `https://openrouter.ai/api/v1` | `OPENROUTER_API_KEY` |

Optional `model` also accepts the corresponding `text-embedding-3-large` model.
OpenRouter requires the `openai/` prefix; direct OpenAI rejects it. Optional
`dimensions` must be positive and at most 1536 for small or 3072 for large;
omitted dimensions default to 512 for either model. For example:

```yaml
embeddings:
  provider: openrouter
  model: openai/text-embedding-3-small
  dimensions: 512
```

Set the selected provider's API key in the process environment, then backfill
existing documents:

```sh
means embed --path ./memory --json
means search "why did we choose Go" --semantic --path ./memory --json
```

To discard existing vectors and regenerate every valid document, including
unchanged documents, use `means embed --force --path ./memory`. This clears the
local embedding cache under its lock before calling the API and incurs fresh API
charges. Markdown files are unchanged. If the run fails, only batches completed
during that run remain in the local cache. Resume with `means embed` without `--force` to
reuse that progress. Refresh and forced rebuilds are CLI-only; MCP does not
expose an `embed` tool.

Once enabled, CLI and MCP create/update/delete maintain embeddings automatically
for **every collection** used by that machine, sending changed document title/body
text to the configured provider. CLI reloads settings each invocation; MCP captures
them at startup, so restart it after changing settings or credentials. Collection
schemas and workflow guidance still reload per tool call. Offline collection
operations never require API credentials. Bootstrap does not generate vectors;
run `means embed` explicitly to backfill existing or externally edited documents.
Each document has one vector for `Title: ` plus its title, two newlines, and its
exact Markdown body. Application data is excluded; data-only edits reuse the
vector. A title or body change reuses a matching shared vector or generates one. Inputs are not chunked
or truncated; inputs exceeding the provider's token limit fail. This version
uses the provider's limit errors rather than a local tokenizer.

When the cache matches the current embedding profile, create and update store
the vector before writing the document; a cache stored under a different profile
is left untouched instead, as described under OpenRouter below. API or local cache-write
errors leave the document unchanged. Delete removes the local vector before
removing the document, without an API call. Cache and Markdown are separate files,
not an atomic transaction: a later document-write failure or crash can leave a
stale or orphan vector. Search skips stale vectors and documents no longer visible;
`means embed` repairs the cache.
External edits can still race the final hash check and document replacement.

`embed` scans the current collection, refreshes missing/changed vectors, and
removes vectors for deleted, malformed, duplicate, and newly nested documents.
It sends document input to the configured endpoint and may incur charges.
Semantic search sends only the query and never writes the embedding cache.
Each request has a 60-second timeout and
no automatic retries. Refreshes send up to 32 changed documents per request,
process batches sequentially, and replace the JSONL cache once per completed batch.
Responses are matched by index, even if returned out of order. An invalid or
failed batch contributes no vectors; earlier completed batches remain cached.
Over-limit documents fail their whole batch without truncation. Single-document
create/update operations still use one request.
CLI and MCP embedding progress goes to stderr: document IDs for single writes,
completed/total changed documents for batches,
and refresh counts for generated, reused, and removed
vectors. Logs omit document/query text, vectors, and credentials. CLI `--json`
suppresses progress so errors remain valid JSON on stderr. MCP progress remains
on stderr, separate from protocol messages on stdout.
Redirect stderr to suppress progress. Semantic search emits no progress messages.
Read, list, doctor, full-text search, and literal search stay offline. No watcher
or managed service is required; direct file edits are detected on the next refresh.

Semantic search requires a nonempty query and cannot combine with `--literal`.
It uses stored vectors that match the current title/body and embedding configuration.
Documents with missing or stale vectors are skipped. A missing, corrupt, or
incompatible cache produces no semantic hits; run `means embed` to rebuild it.
Search does not prune vectors or repair the cache. If no eligible vectors exist,
it returns without a query API call. Search reads the atomically replaced cache
without taking the lock, so it neither waits for `means embed` or document writes
nor blocks them.
It ranks all eligible documents by cosine similarity, descending, with ID order
for ties. Scores must be at least **0.30** by default. Override this with
`--min-score NUMBER` (requires `--semantic`); values must be finite and between
-1 and 1. Higher thresholds return fewer results. Use `--min-score -1` to include
all scores, or `--min-score 0` to include zero and positive scores. The threshold
is inclusive and applies at full precision before `--limit`, together with exact
data filters. `has_more` counts only results that pass these filters.

The default is a starting point for the default embedding model, not a guarantee
of relevance across models or collections. Inspect scores for representative
queries before choosing a different threshold:

```sh
means search openai --semantic --min-score 0.3 --path ./issues
```

Semantic text tables include a score column rounded to three decimal places.
JSON hits contain the full-precision `score` instead of `match`; semantic results
have no literal-match excerpt. Use `--with-body --json` for bodies. Existing
diagnostics behavior applies. Full-text search remains the default.

The local cache is `.means/embeddings.jsonl`, separate from `.means/documents.jsonl`.
It contains float vectors, IDs, input hashes, a version/model/dimension/endpoint
profile, and a record checksum. It is derived local data, excluded by `.means/`
in `.gitignore`. Atomic file replacements under `.means/embeddings.lock` protect
concurrent means operations. Lock waits stop after five seconds with a "busy"
error; semantic search does not take the lock. Missing, corrupt,
or obsolete cache data regenerates on demand, potentially incurring API charges;
permission errors and symlinks in the local cache cause failures. Do not delete cache files while
embedding operations run. There is no SQLite dependency. Quantized vectors,
frontmatter sharing, chunking, and hybrid ranking are not implemented yet.

#### Sharing embeddings across Git worktrees

Run `means embed` once per collection in the checkout that has your existing
vectors. This shares current vectors without another document API call.
Missing or stale inputs can still incur charges. New writes and refreshes
share generated vectors automatically.

A fresh worktree can immediately use semantic search and `doctor` without
copying files. Both read only vectors for visible documents with matching
titles, bodies and embedding profiles. Search still sends the query to the
provider. Run `means embed` in the new worktree to populate its local cache.
Two worktrees that request the same new input at the same time may both pay
for it.

Means uses Git on PATH to locate the common Git directory. If Git cannot
identify a standard checkout or linked worktree, only the local cache is used.
Each `means-embeddings-<profile hash>` directory there contains one checksummed
file per input hash. Collections in the same repository can reuse identical
inputs. Separate clones do not share files. The cache stays out of commits.

If a shared entry cannot be read or written, Means continues with the local
cache. Text commands and MCP report the first access failure per operation
on stderr. CLI JSON mode suppresses progress messages. Doctor includes the
warning in its report. Search skips documents with no usable vector. Writes
and refreshes may need to pay for missing vectors. Once access is restored,
run `means embed` to share current local vectors again.

Deleting a document or pruning a local cache leaves shared versions available
to other worktrees. A forced refresh ignores shared vectors until it completes,
including when resumed. It publishes fresh vectors without clearing other
worktrees' local caches. Old versions accumulate. To reclaim space, remove
the relevant `means-embeddings-<profile hash>` directory when no worktree is
using it. Local caches remain usable.

#### Migrating collection embedding settings

Move the `embeddings` block from each `MEANS.md` into this machine's user config,
then remove it from `MEANS.md`. Even legacy `embeddings: false` must be removed.
Means rejects legacy collection settings with migration guidance; it never copies
settings automatically or enables external API calls just because a collection
contains them. Choose one provider/model/dimension profile for this machine.
There are no collection overrides or named profiles. Keep credentials in the
process environment, not in either configuration file.

Existing compatible `.means/embeddings.jsonl` caches remain usable: moving the
settings does not change their profile identity. Other machines generate their
own vectors after configuration; documents and MEANS.md remain portable. Run
`means embed --path ./collection` to populate or reconcile each local cache.

#### OpenRouter

[OpenRouter supports embedding requests](https://openrouter.ai/docs/api/api-reference/embeddings/submit-an-embedding-request)
for OpenAI models. Use `embeddings: {provider: openrouter}` in the user config and set
`OPENROUTER_API_KEY`. Neither `OPENAI_API_KEY` nor a base URL override is required.

`MEANS_EMBEDDING_BASE_URL` overrides the selected provider's endpoint for proxies
or testing. `MEANS_EMBEDDING_API_KEY` overrides its credential. Changing the URL
does not change the provider, model, or credential selection. Missing credentials
fail; means never falls back to another provider's key. Endpoint overrides and
credentials are never loaded from collection files. Changing the provider, endpoint, model, or dimensions
invalidates the local vector profile. The next refresh can reuse shared vectors for the new profile.

Only `means embed` (including `--force`) replaces an intact cache stored under a
different profile. While the profiles differ, create, update, append, and delete
still write documents but leave the cache file untouched and make no embedding
request, so a temporary endpoint or model override cannot discard vectors you
already paid for. Semantic search and doctor treat the stored vectors as unusable
until the settings match again or `embed` refreshes them. Documents written in
the meantime have missing or stale vectors, and deleted ones leave orphaned
vectors, until the next `embed`.

### Updating documents

For an interactive edit, set an editor executable and run:

```sh
EDITOR=vi means edit <id> --path ./memory
```

Means uses `$VISUAL`, falling back to `$EDITOR`. The value must be an executable
name or path; use a wrapper script for editor arguments. The editor must wait
until editing is complete. Means opens a private temporary Markdown copy and
keeps the original file unchanged until the editor exits successfully, the
document passes validation against the freshly loaded schema, and the original
hash still matches. Enabled embeddings use the same maintenance as `update`.
Editor output goes to stderr so JSON results stay on stdout.

Keep the ID unchanged. Edited metadata replaces the old metadata, including
removing omitted keys and retaining literal null values. Edited `created_at` and
`updated_at` values are ignored. Saving re-encodes the frontmatter as YAML. Editor or
save failures retain the temporary copy and report its path for recovery. Successful
saves remove it. Hash checks have the same external-write race limitation as update.

For automation, keep using the structured merge-patch interface below.

Read before updating. JSON show/create/update results include an ID, frontmatter,
body, and a SHA-256 hash of the exact stored file bytes. Supply that hash with
only the fields to change:

```sh
means update <id> --path ./memory --input - --json <<'JSON'
{
  "hash": "<hash from show --json>",
  "frontmatter": {"title": "Corrected title", "data": {"tags": ["decision"]}}
}
JSON
```

Metadata uses JSON Merge Patch: omitted keys remain, nested objects merge,
`null` deletes a key, and arrays replace. This patch format cannot set a literal
null metadata value. Supply `body` to replace the whole Markdown body; omit it
to keep the existing body or use `""` to clear it. IDs cannot be patched.
Updates validate the resulting document and reject stale hashes. On conflict,
read again and review the intervening changes before retrying. Updates use a
same-directory temporary replacement, but do not lock the document against a
write racing the final replacement.

To change data fields or the title without reading a hash first, use `set`:

```sh
means set <id> status=done --path ./issues
means set <id> priority=high tags+=urgent tags-=later --path ./issues
means set <id> tags=null --title "Renamed issue" --path ./issues --json
```

`KEY` names a field under `data`. Dots address nested objects. For example,
`owner.name=Ada` creates the `owner` object if it is missing, provided the
schema allows it. `VALUE` is parsed as JSON when possible and is
otherwise a string, so quote JSON strings that look like numbers or booleans
(`'code="042"'`). `KEY=null` deletes the field. `KEY+=VALUE` appends to an array
unless an equal element exists, creating the array if the field is missing;
`KEY-=VALUE` removes all equal elements. Edits apply in order. Set replaces the
metadata as a whole, so existing literal null values are kept. Body changes use
`update`, `append`, or `edit`. Set shares append's edit lock (see below), reads
the latest document under it, and uses the same validation and embedding
maintenance as `update`. Pass `--hash HASH` from `show --json` to require a
specific version. JSON returns the updated document and its new hash. MCP
clients use `update` with a hash.

To add text to the end of the body, use `append`:

```sh
means append <id> "More text." --path ./memory
means append <id> --body-file ./addition.md --path ./memory
```

Use `--body-file -` to read text from stdin. For structured input, use
`--input FILE|-` with `{"body":"\n\nMore text.\n"}`.
Do not combine these input modes. Text is appended exactly, with no added spaces
or newlines. Empty text leaves the body unchanged. Append bumps `updated_at`, so
the frontmatter is re-encoded; filenames and permissions are preserved. Means serializes appends and sets using
`.means/edit.lock`, with a context-aware wait of up to five seconds. It reads
the latest document under this lock and uses the same hash checks, validation,
and embedding maintenance as `update`. Other commands and external editors do
not take the edit lock; an external write can still race the final replacement.
No prior read is required. To require a specific version, use `--hash HASH` from
`show --json`, or add `hash` to the JSON input. A supplied hash must be valid
and match. Repeating a hashless append adds the text again. JSON returns the
updated document and its new hash. See `means help append` for examples.

`means doctor --path ./memory --json` checks every visible document against
the current schema without changing files. It reports malformed frontmatter,
invalid means fields, duplicate IDs, and application schema violations. It takes
no positional arguments or structured input and has no result limit. JSON reports
contain `healthy`, `checked`, and `diagnostics`. `checked` counts inspected files,
including malformed files and duplicate occurrences. Each diagnostic has `id`
(empty when unreadable), a collection-relative `path`, and `error`; a file can
have multiple diagnostics. Text reports show a status summary, grouped errors
and warnings with counts, and affected paths with indented messages. Interactive
terminals use green for healthy status, amber for warnings, and red for errors.
Pipes and `NO_COLOR` disable colors; JSON is unchanged.
Healthy collections exit 0; an unhealthy report goes to stdout and exits 1 with
no stderr response. Collection-level failures, such as an invalid schema, exit 1
with an error on stderr instead of a report.

When this machine has embeddings enabled, doctor also reports documents without
usable embeddings, stale vectors, and orphaned vectors with no unique valid
document in the collection. Deleted documents, duplicate IDs, malformed envelopes,
and documents moved into a nested collection can leave orphaned vectors.
Schema-invalid data alone does not make a vector orphaned. Cache corruption or
an incompatible embedding profile is reported as a cache diagnostic; documents
then have no usable embeddings. These findings are warnings: text labels them
`WARNING`, and JSON includes a `warnings` array with the same `id`, `path`, and
`error` fields as diagnostics. The array is omitted when empty. Warnings do not
change `healthy` or the exit code; warnings alone exit 0. Document validation
errors still exit 1, as do failures to complete the check, such as an unreadable
cache. `checked` still counts document files,
not vectors. Run `means embed --path COLLECTION` to refresh and prune vectors.
Doctor makes no API calls, requires no API key, takes no cache lock, and does not
create or modify cache files. Machines without embeddings configured skip these checks.

CLI success goes to stdout; errors go to stderr. With `--json`, ordinary commands
return structured responses and errors such as `{"error":"..."}`. `--path`
defaults to the current working directory. Relative collection and input file
paths both resolve against the process working directory; an input path is not
relative to the selected collection.

## Deleting documents

Read the document, review it, then supply its ID and current hash:

```sh
means show <id> --path ./memory --json
means delete <id> --path ./memory --input - --json <<'JSON'
{"hash":"<hash from show --json>"}
JSON
```

Alternatively, pass the hash directly with `means delete <id> --hash <hash>`.
`--hash` and `--input` are mutually exclusive; both enforce the same checks.

Deletion permanently removes the document file and its optional cached embedding. It preserves directories,
collection configuration, and unrelated files. There is no trash, undo, force
option, or confirmation prompt. For archival, use an application field such as
`data.status` instead. The JSON result is `{"id":"..."}`; text output is the ID.

Missing or duplicate IDs, malformed document envelopes, and stale or invalid
hashes fail without deletion. A repeated deletion fails because the document is
missing. Data that fails the current application schema can still be deleted;
the selected collection must have a valid schema. Collection boundaries apply.
Opted-in embedding operations share a cache lock; external edits do not take it.
A concurrent external write between the hash check and removal can still be
deleted. With embeddings disabled, updates/deletes take no locks. On conflict,
read again and review the changes.

## MCP

`means mcp --path /absolute/collection/path` serves one collection over stdio.
The client starts and owns the subprocess; there is no network listener or
managed daemon. Register the command once per collection to give one agent
multiple collections. Each server advertises its collection identity and the
Markdown workflow from `MEANS.md` at startup. Call `info` for the current
schema and guidance. Other tools are `list`, `search`, `read`, `refs`, `create`,
`update`, `delete`, `schema_set`, and `instructions_set`; they use the same collection behavior as the CLI.
Embedding maintenance on create/update/delete is automatic. Backfills and forced
rebuilds use CLI `means embed`; they are not exposed as MCP tools.
`info` includes the host embedding configuration loaded at startup (or null when disabled).
Use `search` with `semantic: true` for embedding similarity. Optional `min_score`
has the same range and default (0.3) as CLI `--min-score` and requires
`semantic: true`. Give the MCP server
process the same API environment variables as the CLI. Each document call reloads
the schema. Restart the server after changing collection title, description, or
workflow to refresh advertised discovery metadata.

MCP messages use protocol JSON framing regardless of `--json`. Successful tool
results always use `structuredContent` without a redundant text copy; clients
must consume structured results. Tool errors still contain explanatory text.
`--json` only formats CLI help and startup errors; it does not change MCP results.
This repository's
[MCP registration](../.codex/config.toml) serves its
[issues collection](../issues/) by running `mise --quiet run --raw means -- mcp --path ./issues`
from the repository root. The MCP registration sets the working directory and
arguments directly; no collection-specific mise task is needed. Raw mode keeps
stdio connected to the MCP client. Each server startup runs the current source;
restart the server to pick up code changes.

## Migrating earlier collections

List responses now separate malformed and duplicate files into `diagnostics`
instead of mixing error entries into `documents`. Update CLI JSON and MCP consumers
to inspect both arrays. Limits count valid documents only; diagnostics are never
limited. `has_more` indicates additional valid documents, not additional errors.

This version requires MEANS.md configuration; there is no compatibility fallback
or migration command. Migrate every collection, including nested collections,
before running parent operations:

1. Put the contents of `means.schema.json` (or older `schema.json`) under a
   `schema:` field in YAML frontmatter at the start of `MEANS.md`.
2. Move the schema's top-level `title` and `description` annotations to frontmatter
   fields beside `schema` to preserve collection identity.
3. Keep existing workflow text as the Markdown body. If it was in `instructions.md`,
   move it here and remove that obsolete file; it is otherwise treated as a document.
4. Remove the old schema file. Run `means doctor --path COLLECTION` and restart MCP.

JSON objects are valid YAML values, so the old schema can initially be placed
inline after `schema:`, then reformatted as YAML. Quote internal references
such as `'#/$defs/status'` when writing YAML.

A directory containing only an old schema file no longer establishes a boundary.
Any nested MEANS.md now establishes one, even with invalid or missing frontmatter.
Update CLI consumers of init JSON: the old `schema` path field is now `config`.
Schema-set commands still accept JSON, but no longer preserve its formatting.

Earlier versions used filename stems as IDs and flat application frontmatter.
Migrate those files explicitly: preserve the old filename stem as
`frontmatter.id`, retain or add `title`, move application fields under `data`,
and remove `title` from the application's schema properties and required list.
An application field named `id` belongs under `data.id`; it does not replace
the document ID. Bodies can stay unchanged. There is no automatic migration or
legacy fallback.

## Environment files

Means does not read `.env` files. Collections can be cloned or shared, so nothing
in a collection or working directory may supply credentials, select the editor,
or redirect embedding requests. Set `OPENAI_API_KEY`, `OPENROUTER_API_KEY`,
`MEANS_EMBEDDING_API_KEY`, `MEANS_EMBEDDING_BASE_URL`, `VISUAL`, and `EDITOR` in
the process environment: your shell, a tool such as mise or direnv, or the MCP
host's server configuration. Restart MCP after changing credentials.
