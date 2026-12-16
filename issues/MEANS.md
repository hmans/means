---
title: means issues
description: "The means project backlog: bugs, features, design decisions, and planned work on means itself. Use this collection to track priorities, acceptance criteria, and outcomes."
schema:
  $schema: https://json-schema.org/draft/2020-12/schema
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
      uniqueItems: true
    related:
      type: array
      items: { $ref: "#/$defs/docId" }
      uniqueItems: true
    type:
      type: string
      enum: [task, bug, feature]
      description: Task for general work, bug for incorrect behavior, or feature for new functionality.
    status:
      type: string
      enum: [todo, in_progress, done, canceled]
      description: Todo before work starts, in_progress while working, done after acceptance criteria are met, or canceled when intentionally abandoned.
    priority:
      type: string
      enum: [low, normal, high, urgent]
      description: Relative importance, ordered urgent, high, normal, then low.
    tags:
      type: array
      items:
        type: string
        minLength: 1
      uniqueItems: true
      description: Optional labels for grouping related issues.
  required: [type, status, priority]
  additionalProperties: false
app:
  views:
    - title: Open work
      filter: data.status in ["todo", "in_progress"]
      sort: [-data.priority, created_at]
      columns: [title, data.status, data.priority]
    - title: Open bugs
      filter: data.type == "bug" and data.status in ["todo", "in_progress"]
      columns: [title, data.priority]
    - title: TUI work
      filter: '"tui" in (data.tags ?? [])'
      columns: [title, data.status]
    - title: Recently created
      filter: created_at != nil and date(created_at) > now() - duration("168h")
      sort: [-created_at]
      columns: [title, created_at]
    - title: Recently updated
      filter: updated_at != nil and date(updated_at) > now() - duration("168h")
      sort: [-updated_at]
      columns: [title, data.status, updated_at]
---
# Working with means issues

This collection is the means project's own backlog. It contains actionable work,
bugs, and design decisions for this repository.

Use means to create, read, list, search, and update issues. From the repository root:

```sh
mise means list --path ./issues --limit 0 --json
mise means search --path ./issues --filter status=todo --filter priority=normal --json
mise means list --path ./issues --view "Open work" --limit 0 --json
mise means list --path ./issues --where 'data.priority in ["high", "urgent"]' --limit 0 --json
mise means refs <id> --path ./issues --json
mise means read <id> --path ./issues --json
mise means create --path ./issues --input - --json
mise means update <id> --path ./issues --input - --json
```

Read the schema in this file's frontmatter before creating issues. When accessed through MCP, use `info`
for the current schema and these instructions; the tools are `list`, `search`,
`read`, `refs`, `create`, `update`, `delete`, `schema_set`, and `instructions_set`.
To change this workflow, read `info` and use `instructions_set` with its whole-file
hash and the complete replacement instructions. CLI users can use `instructions set`.

Embedding settings belong to the local Means user config, not this collection.
To enable them on this machine, edit `$XDG_CONFIG_HOME/means/config.yaml` (default
`~/.config/means/config.yaml`) and set the provider's API key in the CLI or MCP
host environment. Means does not read `.env` files.
Restart MCP after changing user configuration or credentials. Use
`mise means embed --path ./issues` to populate this machine's disposable cache.
Read/list and ordinary search remain offline.

## Issue content

Means generates `frontmatter.id` and requires a nonempty `frontmatter.title`.
The collection schema validates only `frontmatter.data`: required fields are
`type` (`task`, `bug`, or `feature`), `status` (`todo`, `in_progress`, `done`, or
`canceled`), and `priority` (`low`, `normal`, `high`, or `urgent`). Optional `tags`
are unique, nonempty strings. Supply required data fields explicitly.

Use `parent` for the containing issue, `blocked_by` for prerequisite IDs and
`related` for other related IDs. Run `means refs <id> --path ./issues` to see
both directions. Store each link once.

For creation, use:

```json
{"frontmatter":{"title":"Add a feature","data":{"type":"feature","status":"todo","priority":"normal"}},"body":"Context and acceptance criteria..."}
```

Never supply `id` on creation or inside a frontmatter patch. Use the body for
context, acceptance criteria, reproduction steps, and outcomes. IDs are stored in
frontmatter; they are independent of filenames and remain valid after moves.

## Workflow

1. List all issues and read relevant bodies before proposing or creating work.
   Check for duplicates and inspect any per-document errors.
2. Follow the user's scope and priorities. The `data.tags` value `deferred` marks ideas that
   remain out of scope until the user chooses to pursue them.
3. For agreed work, update its data.status to `in_progress` when starting. Set `done`
   only when acceptance criteria are met, and record the outcome and validation.
   Use `canceled` for intentionally abandoned work.
4. Read before each update and supply the returned `hash`. On conflict, read
   again and reconcile the patch with the new content before retrying.
5. Report relevant issue IDs. Preserve filenames; never create replacement
   issues to bypass conflicts or blindly retry a successful creation.

For example, after reading an issue, update it with:

```json
{
  "hash": "<hash from read>",
  "frontmatter": {"data": {"status": "in_progress"}}
}
```

Include the issue ID as the CLI argument or MCP `id` field. Metadata objects
merge recursively, null deletes a field, and arrays replace entirely. Omit `body`
to preserve it; when supplied, it replaces the full body, so retain useful context.
Updates validate the means envelope and resulting data. Search can match issue
titles/bodies and filter `frontmatter.data` fields such as `type`, `status`, and
`priority`; inspect its diagnostics for malformed files. List and search accept
`--where` (MCP `where`) with the same Expr language as the views above, e.g.
`data.type == "bug" and data.priority in ["high", "urgent"]`. Guard optional
fields such as `data.tags` with `?? []`; an expression error fails the call. Doctor checks all
documents against the current schema. Delete permanently removes a document by
ID and current hash. Prefer status `done` or `canceled` to retain issue history.
