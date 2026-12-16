# Use means from Go

The `github.com/hmans/means/collection` package lets Go applications manage means
collections directly. The CLI, TUI, and MCP server use this same implementation.
The library and binary share one Go module and release version.

Add the dependency:

```sh
go get github.com/hmans/means/collection
```

Use a release that includes the public package. The required Go version is in
the module's `go.mod`. The API is pre-1.0 and can change in minor releases; pin
the module version in your application.

## Open or create a collection

`Load(path)` opens the exact directory supplied. It does not search parents or
create files. `Init(path, schema)` creates a collection and its `.gitignore` rule
for `.means/`. Pass JSON Schema bytes, or `nil` for the example schema (optional
`tags`). `InitConfig(path, content)` accepts a complete `MEANS.md` and preserves
its bytes. Both initializers validate before creating files and refuse to
overwrite an existing `MEANS.md`.

```go
import (
    "context"

    "github.com/hmans/means/collection"
)

c, err := collection.Load("./notes")
if err != nil {
    return err
}

ctx := context.Background()
doc, err := c.Create(ctx, collection.CreateOptions{
    Title: "First note",
    Body:  "Written directly from Go.",
})
if err != nil {
    return err
}
```

`CreateOptions.Data` holds application fields under `frontmatter.data`. Nil means
an empty object; supply fields required by your schema. Means generates the ID.
Creation is not idempotent: each successful call creates another document.
The library normalizes metadata to JSON-compatible values without changing the
input map. Use `encoding/json.Number` to supply exact large integers or decimals;
floating-point values have already lost any precision absent from that value.

`Document` contains the ID, frontmatter, exact body, content hash, and complete
Markdown source. IDs remain valid after file moves or renames. `Path()`,
`Schema()`, `App()`, and `Describe()` expose collection configuration. Returned
schema bytes and views are copies.

## Read and change documents

Read by ID before a change and use the returned hash:

```go
current, err := c.Read(ctx, doc.ID)
if err != nil {
    return err
}
body := "Replacement body."
updated, err := c.Update(ctx, current.ID, current.Hash, collection.Patch{
    Frontmatter: map[string]any{
        "data": map[string]any{"tags": []string{"reviewed"}},
    },
    Body: &body,
})
if err != nil {
    return err
}
_, err = c.Delete(ctx, updated.ID, updated.Hash)
```

`Patch.Frontmatter` merges title/data recursively. Null deletes nested keys;
arrays replace. A nil frontmatter or body leaves that part unchanged. A pointer
to an empty body clears it. IDs cannot be patched. `ReplaceMarkdown` accepts a
complete edited document and replaces metadata instead of merge-patching it,
preserving literal null values. It requires the original ID and content hash.

Means maintains `created_at` and `updated_at` (`collection.CreatedAtField`,
`collection.UpdatedAtField`) in the frontmatter: creation sets both, and every
write that changes a document bumps `updated_at`. Patches containing them fail;
`ReplaceMarkdown` ignores edited values. Legacy documents may lack them.

`Append(ctx, id, hash, text)` adds exact text to the end of the body. It inserts
no spaces or newlines. Pass an empty hash to append to the latest stored version,
or a hash from `Read` to require that version. The returned document has the new
hash. Append serializes calls with a collection-local lock and a context-aware
wait of up to five seconds. It uses the same validation, embedding maintenance,
`updated_at` bump, and permission preservation as a body-only update. Other commands
and external editors do not take the edit lock; the final replacement retains
the external-write race limit described below. Repeating a hashless call appends
the text again.

`Set(ctx, id, hash, edits...)` applies `FieldEdit` values in order to the latest
document under the same lock. Each edit has a frontmatter `Path` starting with
`title` or `data`, an `Op` (`FieldAssign`, `FieldAdd`, or `FieldRemove`), and a
`Value`. Assigning nil deletes a field; assignment creates missing parent
objects. `FieldAdd` appends to an array unless an equal element exists, and
`FieldRemove` removes equal elements. Metadata is replaced as a whole, so
existing literal nulls survive. An empty hash edits the latest version.

Updates and deletion reject observed content changes with `ErrConflict`.
Read again and reconcile the change before retrying. These checks do not lock
external editors out: a write can still race the final replacement or deletion.
Deletion permanently removes the document file. Check `c.Refs(ctx, id)` before
deleting if other documents might refer to it. Each entry in `Incoming` names
a source document and each entry in `Outgoing` names a target. `Field` is a
JSON Pointer under the source's `data`. Check `Unresolved` for unavailable
targets and `Diagnostics` for excluded files. See [document references](guide.md#document-references).

## List, search, and validate

`List` returns documents in filename order by default. `Search` supports full-text,
literal, semantic and data-only queries. Both accept the same metadata filters
and sort keys. This example lists up to ten open bugs updated on or after
December 1, 2026 (UTC), most recently updated first. It uses this repository's
issues collection.

```go
func openBugs(ctx context.Context) (*collection.ListResult, error) {
    issues, err := collection.Load("./issues")
    if err != nil {
        return nil, err
    }
    return issues.List(ctx, collection.ListOptions{
        View:  "Open work",
        Where: `data.type == "bug"`,
        DateTime: []collection.DateTimeFilter{
            {Field: "@updated_at", Op: "on_or_after", Value: "2026-12-01T00:00:00Z"},
        },
        Sort:  []string{"-updated_at", "title"},
        Limit: 10,
    })
}
```

- Find view titles in `issues.App().Views`. `View` matches the exact title.
  Its filter, the [Expr condition](guide.md#expression-filters) in `Where`,
  the partial data match in `Filter` and all `DateTime` comparisons must match.
- Use `@created_at` or `@updated_at` in `DateTimeFilter.Field` for document
  timestamps. A plain key such as `updated_at` selects `data.updated_at`.
  Documents without a valid timestamp do not match that comparison.
- Use [frontmatter paths](guide.md#field-names-across-interfaces) in `Sort`, such as `-data.priority`
  or `created_at`. A nonempty slice replaces the view order. Without either
  sort, the operation keeps its default order. Ranked searches use relevance
  to break ties.

Filters and sorting apply before `ListOptions.Offset` and `Limit`. A zero limit
returns all remaining matches. Use `WithBody` to include bodies. Results omit
content hashes, so read a document before changing it.

Both methods return per-document `Diagnostics` separately from fatal errors and report
`HasMore` after filtering and limits. Malformed files and duplicate IDs are
diagnosed even outside a requested list page. Full-text search updates disposable
caches under `.means/`; it needs write access there.

### Inspect links and summarize matches

Run this example from the repository root. It shows who links to issue
`wmayv`, counts open bugs and groups all open work by priority. The two
views come from [the issues collection](../issues/MEANS.md).

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/hmans/means/collection"
)

func main() {
    ctx := context.Background()
    issues, err := collection.Load("./issues")
    if err != nil {
        log.Fatal(err)
    }
    links, err := issues.Refs(ctx, "wmayv")
    if err != nil {
        log.Fatal(err)
    }
    check(links.Diagnostics)
    for _, link := range links.Incoming {
        fmt.Printf("%s links to %s at %s\n", link.ID, links.ID, link.Field)
    }

    bugs, err := issues.Count(ctx, collection.SearchOptions{View: "Open bugs"})
    if err != nil {
        log.Fatal(err)
    }
    check(bugs.Diagnostics)
    fmt.Println("Open bugs", bugs.Count)

    work, err := issues.GroupBy(ctx, collection.SearchOptions{View: "Open work"}, "data.priority")
    if err != nil {
        log.Fatal(err)
    }
    check(work.Diagnostics)
    fmt.Println("Open work", work.Count)
    for _, group := range work.Groups {
        fmt.Println(group.Value, group.Count)
    }
}

func check(diagnostics []collection.Diagnostic) {
    for _, d := range diagnostics {
        log.Printf("%s: %s", d.Path, d.Error)
    }
}
```

`Count` and `GroupBy` use `SearchOptions`. Leave `Query` empty to count list
matches or supply a query to count search matches. Both totals include all
matches after filters and the semantic score threshold, before pagination.
If you need groups and a total for the same query, use `GroupBy` alone.
Its `Count` already contains the total.

Use [frontmatter paths](guide.md#field-names-across-interfaces) such as
`data.priority` or `title`. Groups follow ascending field order. A nil
`Value` covers missing and null fields. See [grouping matches](guide.md#grouping-matches).

### Validation and diagnostics

Creation, validation, updates, and list/search filters accept JSON-compatible Go
values such as `int` and `[]string`. Public operations normalize them to the same
representation used by stored documents. `MatchesFilter` is a lower-level helper:
its inputs must already use `json.Number`, `[]any`, and `map[string]any`.

Creation and updates validate the means envelope and application data. Reads,
lists, and searches check the envelope but allow data that no longer satisfies
the schema. `ValidateData` checks an application object; `Validate` checks a
complete frontmatter envelope, including ID. `Doctor(ctx)` checks all documents
against the loaded schema and reports `RefKeyword` (`x-means-ref`) values that
name no document in the collection. Its warnings about embedding caches do not make the
collection unhealthy.

Use `errors.Is` with `collection.ErrConflict`, `collection.ErrDuplicateID`,
`collection.ErrValidation`, and `fs.ErrNotExist`. Validation errors retain the
underlying schema error for `errors.As`. Invalid arguments, filesystem failures,
and embedding failures return errors rather than document diagnostics.

## Configuration snapshots

A loaded collection holds a snapshot of `MEANS.md`. Documents are scanned afresh
for each operation, but schemas, identity, instructions, and views are fixed until
you call `Load` again. Reapply host embedding settings and callbacks after reload.

`SetSchema(ctx, path, schema, force)` validates a proposal against existing
documents before installing it. If documents fail, it returns both
`ErrSchemaIncompatible` and a non-nil result with diagnostics. `force` permits
those document violations, but never invalid schemas or filesystem failures.
It can repair a missing or invalid schema in an otherwise valid configuration.
It does not migrate documents or update existing collection snapshots.

`SetInstructions(ctx, hash, instructions)` replaces the entire workflow body.
Use the complete configuration hash from `Describe()`. An empty string clears
the body. Frontmatter bytes and permissions are preserved. Reload afterward to
observe the new instructions through the collection snapshot.

## Watch external changes

Use `Watch(ctx, path)` to receive collection invalidations. Start the watcher
before the initial read, then reload configuration and documents after each event:

```go
watchCtx, cancel := context.WithCancel(ctx)
defer cancel()
events, err := collection.Watch(watchCtx, "./notes")
if err != nil {
    return err
}
// Load the initial snapshot here.
for event := range events {
    if event.Err != nil {
        // Report degraded monitoring: notifications might have been lost.
    }
    // Reload with collection.Load and refresh the data the application needs.
    // A failed reload can retain the previous snapshot until the next event.
}
```

The directory must exist at startup. Its `MEANS.md` may be absent or invalid,
so an editor can keep monitoring while the user repairs configuration.
Watch does not load settings, write files, or contact external services.

Notifications combine changes after 200 milliseconds of quiet. There is no
initial event. They do not identify documents or represent a durable operation
log; extra invalidations are possible. A slow consumer does not block filesystem
monitoring: pending notifications are coalesced in bounded memory.

The watcher covers visible subdirectories and atomic file replacements. It
ignores hidden paths and does not follow symlinks below the root. A nested
`MEANS.md`, even an invalid one, marks a separate collection. Adding or removing
that boundary invalidates the parent, but the nested collection's documents are
excluded. Watch each collection separately; discovery of new collections belongs
to the host application.

On a watcher error, reload the snapshot as well as reporting `event.Err`.
The watcher attempts to restore directory watches and continues. Filesystem
notifications depend on operating-system and filesystem support; use a manual
refresh or application-managed polling when stronger guarantees are needed.
The root directory can be removed and recreated, but its parent must remain.
A root symlink is resolved once at startup.

Cancel the supplied context when finished, including when a consumer stops
receiving. The channel closes after filesystem resources are released.
Drain it after cancellation if the host must wait for cleanup. UI selection,
refresh scheduling, and embedding settings remain under the host's control.

## Host settings and cancellation

The library does not read or bootstrap user configuration, load `.env` files,
or print output. Embeddings are disabled by default. Opt in explicitly:

```go
c = c.WithEmbeddings(&collection.EmbeddingConfig{Provider: "openai"})
result, err := c.Embed(ctx, collection.EmbedOptions{})
```

`WithEmbeddings` copies the settings. They are validated and defaulted when used.
`EmbeddingConfig.WithDefaults()` validates and returns resolved settings upfront.
Model and dimension defaults are `text-embedding-3-small` and 512; OpenRouter
requires provider `openrouter` and the `openai/` model prefix. Credentials and
endpoint overrides come from the process environment, as described in the
[embedding guide](guide.md#opt-in-semantic-search). Configured embedding
maintenance can make creation and title/body updates fail if the API fails.
`EmbedOptions.Force` clears previous vectors before rebuilding; completed batches
remain if a later batch fails. Semantic search embeds only the query.

All document operations, schema installation, and instruction changes take a
non-nil `context.Context`. Cancellation is checked before work starts and during
embedding requests and cache lock waits. Synchronous filesystem work and schema
validation may finish before cancellation is observed. `Load`, `Init`, and
`InitConfig` do not take a context.

A loaded collection can be shared by concurrent callers. Each operation has its
own context. Methods that attach settings or progress callbacks return copies.
Callbacks supplied through `WithEmbeddingProgress` can run concurrently; protect
shared callback state. Do not change caller-owned input maps while an operation
uses them. File updates retain the optimistic concurrency limits described above.
