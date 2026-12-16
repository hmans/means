// Package mcpserver exposes collection operations through MCP.
package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/hmans/means/collection"
	"github.com/hmans/means/internal/userconfig"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const idSchema = `{"type":"object","properties":{"id":{"type":"string","pattern":"^[A-Za-z0-9][A-Za-z0-9_-]*$","maxLength":128,"description":"Stored frontmatter.id, not a filename or path."}},"required":["id"],"additionalProperties":false}`

const countSchema = `"group_by":{"type":"string","minLength":1,"description":"Count all matches by one field (id, title, created_at, updated_at or data.FIELD with nested paths). Implies count. Returns count, groups of {value,count} in ascending field order, and diagnostics. Missing and null share the last group. Arrays and objects count as whole values."},"count":{"type":"boolean","description":"Return only count and diagnostics for all matches before pagination, after filters and any semantic score threshold."}`

const dateTimeSchema = `"datetime":{"type":"array","description":"ANDed datetime comparisons against @created_at and @updated_at on documents or literal keys under data (a leading @ is reserved for document timestamps), applied before limits in every mode. Values are RFC 3339 strings with timezone and at most 9 fractional digits (no leap seconds or date-only values). Compare instants across offsets; before/after are exclusive, on_or variants inclusive. Missing, non-string or invalid document values do not match. No schema annotation required; exact filter semantics unchanged.","items":{"type":"object","properties":{"field":{"type":"string","minLength":1},"op":{"type":"string","enum":["before","after","on_or_before","on_or_after"]},"value":{"type":"string"}},"required":["field","op","value"],"additionalProperties":false}}`

const instructions = `This server works with one Markdown collection. Call info
to learn the schema for frontmatter.data before creating documents. Means owns
frontmatter.id (generated and immutable), frontmatter.title (required nonempty
string), and frontmatter.created_at/updated_at (RFC 3339 UTC, maintained by means;
legacy documents may lack them). Creation takes title and optional data (default
{}); do not supply id or timestamps.
List or search documents to find IDs, then read by ID for full bodies.
Set count:true on either tool for totals and diagnostics before pagination.
Use group_by with one field such as data.status to include counts per value.
Use refs to inspect schema-marked outgoing links and backlinks before deleting.
Search matches all query tokens in any order across title/body, ranks with a title boost,
and filters frontmatter.data by value. Set literal:true for substring matching.
List and search accept where, an Expr boolean expression such as
data.status in ["todo", "in_progress"], ANDed with other filters before limits,
and sort, an array of keys such as ["data.status", "-title"] (- descends) that
orders results before limits; in search it replaces relevance order. view names a
MEANS.md app.views entry by exact title (listed by info) and ANDs its filter. Explicit sort keys override the view sort.
With embeddings configured in the machine-local Means user config, create/update/delete maintain local
title/body embeddings automatically. API/cache errors prevent document mutations.
Set semantic:true on search for cosine ranking of stored document vectors; this
sends only the query to the configured embedding endpoint. Search never changes
document vectors and skips missing or stale vectors; use the CLI command
means embed to refresh them. It
requires a nonempty query and cannot combine with literal:true. Semantic hits
have score instead of match; min_score defaults to 0.3 (inclusive, before limit).
Override min_score from -1 to 1; -1 includes all scores. It requires semantic:true.
Embedding refresh is CLI-only, via means embed (optionally --force).
Embeddings use a separate
.means/embeddings.jsonl cache and lock. Git worktrees also share vectors
for matching titles, bodies and profiles in the common Git directory. API calls may incur
charges. Keys and endpoint overrides come from the server process environment.
User settings come from $XDG_CONFIG_HOME/means/config.yaml (default
~/.config/means/config.yaml) and apply to all collections. They are read at startup;
restart after editing them. MEANS.md contains only collection identity/schema/workflow.
Full-text search refreshes a disposable .means/search/ index on each call, reads
and hashes all visible documents, and closes the index before returning. There
is no watcher. Concurrent searches wait up to five seconds for a cache lock.
IDs are stored values, independent of filenames. Lookup scans visible
subdirectories, stopping at any directory containing MEANS.md, even if invalid.
Nested collections have independent IDs, schemas, and MEANS.md guidance.
Renames within a collection preserve identity. Duplicate IDs are errors. Patches
may change title and data, never id.
Title changes preserve existing filenames.
Creation validates the current schema and is not idempotent: do not retry a
successful creation. Reads and lists validate the means envelope but not the data schema;
inspect diagnostics in list results. Schema and document edits take effect
on the next tool call. Read before update: supply its hash and only the fields to
patch. A stale hash fails; read again and review changes before retrying. Metadata
uses JSON Merge Patch (objects merge, null deletes, arrays replace); body replaces
the whole body when supplied. Delete permanently removes a document by ID and
hash from read, without validating existing application data. Missing or duplicate
IDs, malformed envelopes, and stale hashes fail. There is no undo. Directories
and configuration remain. Concurrent writes can race the final removal.
Use schema_set with a schema object or boolean and optional force boolean to
validate and install a replacement. Document violations block installation unless
force is true; diagnostics are always returned. Invalid schemas and filesystem
errors cannot be forced. No documents are rewritten. Checks cover current data,
not all possible future data, and concurrent edits can race installation.
The Markdown body of MEANS.md supplies collection-specific
workflow guidance. It is not a document and is excluded from listing and reading.
Call info for the exact body in instructions and the whole MEANS.md hash.
Use instructions_set with hash and instructions to replace that body (empty clears
it). Frontmatter bytes and file permissions are preserved. Stale hashes fail;
call info again and reconcile before retrying. Restart the server to refresh discovery
descriptions and connection instructions after editing collection metadata.`

const startupInstructions = `Call info for the current schema and detailed guidance.
List or search to find IDs, then read before updating or deleting with its hash.
Check refs for incoming links before deletion. Delete leaves those links in place.
Deletion is permanent; a repeated deletion fails. Create and
update validate frontmatter.data against the current schema. Stored IDs are not
filenames. Creation is not idempotent; do not retry a successful create.
Use schema_set to validate and install schema changes; force permits document violations.
Use instructions_set with the hash from info to replace the MEANS.md workflow body.`

func collectionPurpose(info *collection.Description) string {
	purpose := "Collection: " + info.Title + "."
	if info.Description != "" {
		purpose += "\n" + info.Description
	}
	return purpose
}

func collectionStartupInstructions(info *collection.Description) string {
	text := collectionPurpose(info) + "\n\n" + startupInstructions
	if info.Instructions != "" {
		text += "\n\nCollection workflow (MEANS.md):\n" + info.Instructions
	}
	return text
}

// New validates the selected collection and builds a server bound to its path.
// Each call reloads the collection so external schema edits take effect immediately.
func New(path, version string) (*mcp.Server, error) {
	return NewWithEmbeddingProgress(path, version, nil)
}

// NewWithEmbeddingProgress reports embedding work through progress. Concurrent
// calls may invoke progress concurrently; callers must serialize their output.
func NewWithEmbeddingProgress(path, version string, progress func(string)) (*mcp.Server, error) {
	cfg, warning, err := userconfig.Open()
	if err != nil {
		return nil, err
	}
	c, err := collection.Load(path)
	if err != nil {
		return nil, err
	}
	c = c.WithEmbeddings(cfg.Embeddings)
	path = c.Path()
	info := c.Describe()
	server := mcp.NewServer(&mcp.Implementation{Name: "means", Title: info.Title, Description: info.Description, Version: version},
		&mcp.ServerOptions{Instructions: collectionStartupInstructions(info)})
	for _, tool := range []toolDefinition{
		{
			name:        "instructions_set",
			description: "Replace the MEANS.md Markdown workflow body using the whole-file hash from info. Supply the complete replacement in instructions; an empty string clears it. Preserves exact frontmatter bytes and permissions. Requires valid collection configuration; does not validate or change documents. Stale hashes fail: call info again and reconcile before retrying. Returns hash, title, description, and exact instructions. Observed concurrent changes reject replacement; external writes can still race the final check and rename. Restart to refresh startup guidance.",
			schema:      `{"type":"object","properties":{"hash":{"type":"string","pattern":"^[0-9a-f]{64}$","description":"Whole MEANS.md hash returned by info."},"instructions":{"type":"string","description":"Complete replacement Markdown body; empty string clears it."}},"required":["hash","instructions"],"additionalProperties":false}`,
			destructive: true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				return c.SetInstructions(ctx, args["hash"].(string), args["instructions"].(string))
			},
		},
		{
			name:        "schema_set",
			description: "Validate and install a JSON Schema for this collection. Pass schema as an object or boolean, not a string. Optional force (default false) permits existing document violations but never invalid schemas or filesystem errors. Returns installed, healthy, checked, and diagnostics. Rejection is a tool error with structured diagnostics and leaves the schema unchanged. Checks current data, not abstract schema compatibility. Does not rewrite documents; concurrent edits can race installation. Can repair an invalid or missing schema in otherwise valid MEANS.md frontmatter while this server remains running. Malformed YAML requires a direct edit. Preserves identity and Markdown body; frontmatter may be reformatted. Restart to refresh discovery metadata.",
			schema:      `{"type":"object","properties":{"schema":{"type":["object","boolean"],"description":"Complete self-contained JSON Schema. Draft 2020-12 by default; external references are unsupported."},"force":{"type":"boolean","default":false}},"required":["schema"],"additionalProperties":false}`,
			destructive: true,
			runPath: func(ctx context.Context, path string, arguments json.RawMessage) (any, error) {
				// Keep the raw schema bytes so the supplied key order survives.
				var args struct {
					Schema json.RawMessage `json:"schema"`
					Force  bool            `json:"force"`
				}
				if err := json.Unmarshal(arguments, &args); err != nil {
					return nil, err
				}
				return collection.SetSchema(ctx, path, args.Schema, args.Force)
			},
		},
		{
			name:        "info",
			description: "Return current collection identity, schema, path, views (MEANS.md app.views titles, filters, default sort keys, and table columns, usable as list/search view), exact MEANS.md body as instructions, whole-file hash, and tool usage guidance as usage. Call before creating documents or replacing the workflow with instructions_set.",
			schema:      `{"type":"object","additionalProperties":false}`,
			readOnly:    true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				current := c.Describe()
				views := c.App().Views
				if views == nil {
					views = []collection.AppView{}
				}
				return map[string]any{"path": c.Path(), "schema": c.Schema(),
					"title": current.Title, "description": current.Description,
					"embeddings": c.Embeddings(), "views": views,
					"hash": current.Hash, "instructions": current.Instructions, "usage": instructions}, nil
			},
		},
		{
			name:        "list",
			description: "List valid document IDs and frontmatter in filename order (or sort order), without bodies or hashes. Returns documents, diagnostics, and has_more. Set count:true for only the total and diagnostics before pagination. Use datetime for document timestamps or data fields and where for Expr filters. offset skips valid matching documents (default 0) before limit (default 20; 0 returns all remaining). Malformed documents and every duplicate occurrence are excluded and reported in diagnostics regardless of offset or limit. has_more indicates valid documents after this page. Each call scans current files; changes between calls can shift pages. Read an ID before updating it.",
			schema:      `{"type":"object","properties":{` + dateTimeSchema + "," + countSchema + `,"view":{"type":"string","description":"Exact title of a MEANS.md app.views entry (see info views); ANDs its Expr filter with other filters before offset/limit. Unknown titles fail and list available views; filter errors fail the call like where. Explicit sort keys override the view sort. Columns are ignored."},"sort":{"type":"array","items":{"type":"string","minLength":1},"description":"Metadata sort keys applied before offset/limit: id, title, created_at, updated_at (compared as instants), or data.FIELD (dots address nested fields); prefix - for descending, e.g. [\"data.status\", \"-updated_at\"]. Missing/null values sort last in either direction; mixed types order booleans, numbers, strings, arrays, objects; fields with a schema enum sort in enum order. Final ties use ID (search: relevance order, then ID). In search, sort replaces relevance order; min_score still applies first."},"where":{"type":"string","description":"Expr boolean expression (same language as MEANS.md app.views) over id, title, created_at, updated_at, body, data, and now(); ANDed with other filters before offset/limit. Example: data.status in [\"todo\", \"in_progress\"] and not (\"tui\" in (data.tags ?? [])). Integers are int64, other numbers float64. Compile errors, evaluation errors on any candidate, and non-boolean results fail the call; guard optional fields with ?? or != nil."},"offset":{"type":"integer","minimum":0,"description":"Valid documents to skip before limit; default 0."},"limit":{"type":"integer","minimum":0,"description":"Maximum documents; default 20, 0 for all remaining."}},"additionalProperties":false}`,
			readOnly:    true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				limit, err := limitArg(args)
				if err != nil {
					return nil, err
				}
				offset, err := integerArg(args, "offset", 0)
				if err != nil {
					return nil, err
				}
				where, _ := args["where"].(string)
				view, _ := args["view"].(string)
				opts := collection.SearchOptions{DateTime: dateTimeArg(args), Where: where, View: view, Sort: stringsArg(args, "sort"), Limit: limit}
				if field, ok := args["group_by"].(string); ok {
					return c.GroupBy(ctx, opts, field)
				}
				if args["count"] == true {
					return c.Count(ctx, opts)
				}
				return c.List(ctx, collection.ListOptions{DateTime: opts.DateTime, Where: where, View: view, Sort: opts.Sort, Offset: offset, Limit: limit})
			},
		},
		{
			name:        "search",
			description: "Find documents by ranked full text and/or a partial data filter. All lowercase Unicode query tokens must match across title/body; no stemming, stop-word removal, or query syntax. Title matches are boosted; score ties sort by ID. literal:true uses case-insensitive substring matching in filename order. No query uses filename order. Full-text queries refresh .means/search/ from file hashes, then close it; no daemon. Returns IDs, frontmatter, excerpts, and diagnostics, without bodies or hashes. Filters apply before limit (default 20, 0 for all). Set count:true for only the total and diagnostics before pagination.",
			schema:      `{"type":"object","properties":{` + dateTimeSchema + "," + countSchema + `,"view":{"type":"string","description":"Exact title of a MEANS.md app.views entry (see info views); ANDs its Expr filter with other filters before offset/limit. Unknown titles fail and list available views; filter errors fail the call like where. Explicit sort keys override the view sort. Columns are ignored."},"sort":{"type":"array","items":{"type":"string","minLength":1},"description":"Metadata sort keys applied before offset/limit: id, title, created_at, updated_at (compared as instants), or data.FIELD (dots address nested fields); prefix - for descending, e.g. [\"data.status\", \"-updated_at\"]. Missing/null values sort last in either direction; mixed types order booleans, numbers, strings, arrays, objects; fields with a schema enum sort in enum order. Final ties use ID (search: relevance order, then ID). In search, sort replaces relevance order; min_score still applies first."},"where":{"type":"string","description":"Expr boolean expression (same language as MEANS.md app.views) over id, title, created_at, updated_at, body, data, and now(); ANDed with other filters before offset/limit. Example: data.status in [\"todo\", \"in_progress\"] and not (\"tui\" in (data.tags ?? [])). Integers are int64, other numbers float64. Compile errors, evaluation errors on any candidate, and non-boolean results fail the call; guard optional fields with ?? or != nil."},"query":{"type":"string","description":"Text query. Full text requires all terms; semantic search ranks similarity."},"min_score":{"type":"number","minimum":-1,"maximum":1,"default":0.3,"description":"Inclusive cosine similarity threshold, applied before limit. Requires semantic:true. Use -1 for all scores."},"semantic":{"type":"boolean","default":false,"description":"Opt-in semantic search: embed only the query, rank stored document vectors, return cosine scores instead of excerpts. Never changes document vectors; skips missing or stale vectors (refresh with CLI means embed). Requires a nonempty query and API credentials; cannot combine with literal. May incur charges."},"literal":{"type":"boolean","default":false,"description":"Use the original literal substring search without an index."},"filter":{"type":"object","description":"Partial match against frontmatter.data; e.g. {\"priority\":\"normal\",\"type\":\"feature\"}."},"limit":{"type":"integer","minimum":0,"description":"Maximum matches; default 20, 0 for all."}},"additionalProperties":false}`,
			readOnly:    true,
			openWorld:   true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				limit, err := limitArg(args)
				if err != nil {
					return nil, err
				}
				query, _ := args["query"].(string)
				where, _ := args["where"].(string)
				view, _ := args["view"].(string)
				filter, _ := args["filter"].(map[string]any)
				literal, _ := args["literal"].(bool)
				semantic, _ := args["semantic"].(bool)
				var minScore *float64
				if value, exists := args["min_score"]; exists {
					n, err := value.(json.Number).Float64()
					if err != nil {
						return nil, fmt.Errorf("min_score must be a finite number from -1 to 1")
					}
					minScore = &n
				}
				opts := collection.SearchOptions{Query: query, Filter: filter, DateTime: dateTimeArg(args), Where: where, View: view, Sort: stringsArg(args, "sort"), Limit: limit, Literal: literal, Semantic: semantic, MinScore: minScore}
				if field, ok := args["group_by"].(string); ok {
					return c.GroupBy(ctx, opts, field)
				}
				if args["count"] == true {
					return c.Count(ctx, opts)
				}
				return c.Search(ctx, opts)
			},
		},
		{
			name:        "read",
			description: "Read by stored ID, independent of filename. Returns frontmatter, exact body, and the content hash required for update. Missing and duplicate IDs fail.",
			schema:      idSchema,
			readOnly:    true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				return c.Read(ctx, args["id"].(string))
			},
		},
		{
			name:        "refs",
			description: "List direct x-means-ref links by stored ID. Outgoing and incoming entries give the other ID and title and the source field as a JSON Pointer under data. Unresolved targets have unresolved:true instead of a title. Check diagnostics for excluded files. Missing or duplicate requested IDs fail.",
			schema:      idSchema,
			readOnly:    true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				return c.Refs(ctx, args["id"].(string))
			},
		},
		{
			name:        "create",
			openWorld:   true,
			description: "Create a document with a required title, optional application data, and optional Markdown body. Call info for the data schema. Means generates the ID. Each successful call creates another document.",
			schema:      `{"type":"object","properties":{"frontmatter":{"type":"object","properties":{"title":{"type":"string","minLength":1},"data":{"type":"object","description":"Application fields validated against the schema returned by info. Omit for {}."}},"required":["title"],"additionalProperties":false},"body":{"type":"string","description":"Markdown body, preserved exactly; defaults to empty."}},"required":["frontmatter"],"additionalProperties":false}`,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				body, _ := args["body"].(string)
				frontmatter := args["frontmatter"].(map[string]any)
				data, _ := frontmatter["data"].(map[string]any)
				return c.Create(ctx, collection.CreateOptions{Title: frontmatter["title"].(string), Data: data, Body: body})
			},
		},
		{
			name:        "update",
			openWorld:   true,
			description: "Patch title/data or replace the body using the hash from read. Omit unchanged fields; null deletes nested data keys. The ID cannot change. A stale hash fails; read again before retrying.",
			schema:      `{"type":"object","properties":{"id":{"type":"string","pattern":"^[A-Za-z0-9][A-Za-z0-9_-]*$","maxLength":128},"hash":{"type":"string","pattern":"^[0-9a-f]{64}$","description":"Content hash returned by read."},"frontmatter":{"type":"object","properties":{"title":{"type":"string","minLength":1},"data":{"type":"object","description":"Merge patch for application data. Null values delete nested keys; arrays replace."}},"additionalProperties":false},"body":{"type":"string","description":"Replacement Markdown body; omit to retain."}},"required":["id","hash"],"minProperties":3,"additionalProperties":false}`,
			destructive: true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				patch := collection.Patch{}
				patch.Frontmatter, _ = args["frontmatter"].(map[string]any)
				if value, exists := args["body"]; exists {
					body := value.(string)
					patch.Body = &body
				}
				return c.Update(ctx, args["id"].(string), args["hash"].(string), patch)
			},
		},
		{
			name:        "delete",
			description: "Permanently remove one document by ID and the hash from read. Returns the deleted ID. Missing or duplicate IDs, malformed envelopes, and stale hashes fail. Does not validate existing application data. Preserves directories and configuration. No undo; concurrent writes can race removal.",
			schema:      `{"type":"object","properties":{"id":{"type":"string","pattern":"^[A-Za-z0-9][A-Za-z0-9_-]*$","maxLength":128},"hash":{"type":"string","pattern":"^[0-9a-f]{64}$","description":"Content hash returned by read."}},"required":["id","hash"],"additionalProperties":false}`,
			destructive: true,
			run: func(ctx context.Context, c *collection.Collection, args map[string]any) (any, error) {
				return c.Delete(ctx, args["id"].(string), args["hash"].(string))
			},
		},
	} {
		tool.description = collectionPurpose(info) + "\n\n" + tool.description
		if err := addTool(server, path, tool, progress, cfg.Embeddings); err != nil {
			return nil, err
		}
	}
	if warning != nil && progress != nil {
		progress("Warning: " + warning.Error())
	}
	return server, nil
}

// stringsArg returns a schema-validated array of strings, or nil when absent.
func dateTimeArg(args map[string]any) []collection.DateTimeFilter {
	var dateTime []collection.DateTimeFilter
	if values, ok := args["datetime"].([]any); ok {
		for _, value := range values {
			f := value.(map[string]any)
			dateTime = append(dateTime, collection.DateTimeFilter{Field: f["field"].(string), Op: f["op"].(string), Value: f["value"].(string)})
		}
	}
	return dateTime
}

func stringsArg(args map[string]any, name string) []string {
	values, _ := args[name].([]any)
	var out []string
	for _, value := range values {
		out = append(out, value.(string))
	}
	return out
}

func limitArg(args map[string]any) (int, error) {
	return integerArg(args, "limit", 20)
}

func integerArg(args map[string]any, name string, defaultValue int) (int, error) {
	if value, exists := args[name]; exists {
		n, ok := new(big.Rat).SetString(value.(json.Number).String())
		if !ok || !n.IsInt() || !n.Num().IsInt64() {
			return 0, fmt.Errorf("%s is too large", name)
		}
		result := int(n.Num().Int64())
		if int64(result) != n.Num().Int64() {
			return 0, fmt.Errorf("%s is too large", name)
		}
		return result, nil
	}
	return defaultValue, nil
}

type toolDefinition struct {
	name, description, schema string
	readOnly                  bool
	openWorld                 bool
	destructive               bool
	run                       func(context.Context, *collection.Collection, map[string]any) (any, error)
	runPath                   func(context.Context, string, json.RawMessage) (any, error) // Operations that need no valid current schema.
}

func addTool(server *mcp.Server, path string, tool toolDefinition, progress func(string), embeddings *collection.EmbeddingConfig) error {
	schema, err := jsonschema.UnmarshalJSON(bytes.NewBufferString(tool.schema))
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("tool.json", schema); err != nil {
		return err
	}
	validator, err := compiler.Compile("tool.json")
	if err != nil {
		return err
	}
	server.AddTool(&mcp.Tool{
		Name: tool.name, Description: tool.description, InputSchema: schema,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: tool.readOnly,
			DestructiveHint: &tool.destructive, OpenWorldHint: &tool.openWorld},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// Decode and validate ourselves: generic SDK handlers decode arbitrary
		// metadata through float64, which can lose large integers and decimals.
		data := req.Params.Arguments
		if len(data) == 0 {
			data = json.RawMessage(`{}`)
		}
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err == nil {
			err = validator.Validate(value)
		}
		if err != nil {
			return toolError(fmt.Errorf("invalid arguments: %w", err)), nil
		}
		if err := ctx.Err(); err != nil {
			return toolError(err), nil
		}
		var output any
		if tool.runPath != nil {
			output, err = tool.runPath(ctx, path, data)
		} else {
			var c *collection.Collection
			c, err = collection.Load(path)
			if err == nil {
				output, err = tool.run(ctx, c.WithEmbeddings(embeddings).WithEmbeddingProgress(progress), value.(map[string]any))
			}
		}
		rejected := errors.Is(err, collection.ErrSchemaIncompatible)
		if err != nil && !rejected {
			return toolError(err), nil
		}
		if rejected {
			output = struct {
				Error string `json:"error"`
				*collection.SchemaSetResult
			}{err.Error(), output.(*collection.SchemaSetResult)}
		}
		// Preserve exact JSON numbers in the structured wire response.
		encoded, err := json.Marshal(output)
		if err != nil {
			return toolError(err), nil
		}
		result := &mcp.CallToolResult{IsError: rejected, StructuredContent: json.RawMessage(encoded), Content: []mcp.Content{}}
		if rejected {
			result.Content = []mcp.Content{&mcp.TextContent{Text: string(encoded)}}
		}
		return result, nil
	})
	return nil
}

func toolError(err error) *mcp.CallToolResult {
	result := &mcp.CallToolResult{}
	result.SetError(err)
	return result
}
