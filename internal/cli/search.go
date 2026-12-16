package cli

import (
	"fmt"
	"strings"

	"github.com/hmans/means/collection"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/spf13/cobra"
)

func newSearchCommand(opts *options) *cobra.Command {
	var limit int
	var filters filterFlags
	var literal bool
	var semantic bool
	var minScore float64
	var withBody bool
	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Find documents by ranked full text and application data",
		Long: `Find documents by words in their title/body, ranked by relevance.
Use --literal for a case-insensitive substring or --semantic for embedding similarity;
these modes are exclusive. Semantic search requires configured embeddings and a
nonempty query, sends the query to the provider, and skips stale/missing vectors.
Run embed to refresh vectors. --min-score applies only to semantic search.
Combine --filter KEY=VALUE, RFC 3339 datetime flags, --view, and --where with AND
before --limit. --view TITLE applies a MEANS.md app.views filter and default order
by exact title. --sort overrides the view order. Unknown titles fail and list available views (info --json shows them).
Text tables default to ID and title. When a view specifies columns, the CLI
prepends ID if the view omits it.
--columns KEY[,KEY...] replaces all columns, including ID. Use data paths
(dots nest) or @id, @title, @created_at, @updated_at. Repeat the flag or
quote lists with spaces, as in --columns "@title, status".
Semantic tables always include SCORE. Column selection leaves JSON unchanged.
Omit the query to filter only by data. Default limit is 20; 0 returns all.
--sort KEY[,KEY...] (data fields, @id, @title, @created_at, @updated_at) replaces relevance
or filename order before --limit, after --min-score; ties keep relevance order for
ranked searches, else ID. Missing/null values sort last. Use priority for
data.priority and @title for the document title. See list --help.
--group-by FIELD counts matches per value before pagination. Use one data path
(dots nest) or @id, @title, @created_at, @updated_at. It implies --count.
Groups follow ascending field order including schema enums. Missing and null
share the last group. Arrays and objects count as whole values. JSON returns
count, groups (value and count), and diagnostics. Text shows a table followed
by diagnostics. Document sort and column options do not change the groups.
--count alone prints the total after filters and before pagination. Diagnostics go to
stderr. With --json it returns only count and diagnostics. Zero matches succeed.
With --count, --columns and --with-body do not affect the output. Both flags
are still validated, and --with-body requires --json.
For document results, --json includes metadata and excerpts; --with-body adds bodies. Inspect diagnostics
for malformed/duplicate documents; finding no matches still exits successfully.
Standard JSON returns documents, diagnostics, has_more; hashes are omitted. Invalid arguments
and collection-level failures exit 1. Text search requires all words to match.
Filter keys name fields directly under data; objects match supplied keys recursively,
arrays match in full, and a missing field never matches. Quote JSON in shell arguments.
Datetimes need timezone offsets; before/after are exclusive, on-or variants inclusive.
--where takes an Expr expression (as in MEANS.md views) over id, title, created_at,
updated_at, body, data, and now(), e.g. 'data.priority in ["high", "urgent"] and not ("tui" in (data.tags ?? []))'.
Integers are int64, other numbers float64. Compile errors, evaluation errors for any
candidate document, and non-boolean results fail the command; guard optional
fields with ?? or != nil. View filters fail the same way (the TUI instead skips
and reports failing documents). See docs/guide.md for the language reference.`,
		Example: `  means search schema --group-by status --path ./issues
  means search schema --path ./issues --count
  means search schema --path ./issues --json
  means search openai --semantic --min-score 0.3 --path ./issues
  means search "deployment timeout" --literal --path ./memory --json
  means search --path ./issues --filter priority=normal --filter type=feature --json
  means search --after @created_at=2026-10-01T00:00:00Z --before @created_at=2026-11-01T00:00:00Z --json
  means search memory --filter 'tags=["important"]' --limit 0 --json
  means search timeout --view "Open work" --path ./issues
  means search schema --path ./issues --columns @title,status,@updated_at
  means search timeout --sort -@created_at --path ./memory
  means search --where 'created_at != nil and date(created_at) > now() - duration("168h")' --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if withBody && !opts.json {
				return fmt.Errorf("--with-body requires --json")
			}
			options, err := filters.parse()
			if err != nil {
				return err
			}
			query := ""
			if len(args) == 1 {
				query = args[0]
			}
			c, err := opts.loadCollection()
			if err != nil {
				return err
			}
			var threshold *float64
			if cmd.Flags().Changed("min-score") {
				threshold = &minScore
			}
			options.Query, options.Limit, options.WithBody = query, limit, withBody
			options.Literal, options.Semantic, options.MinScore = literal, semantic, threshold
			columns, err := filters.tableColumns(c, semantic)
			if err != nil {
				return err
			}
			if len(filters.groupBy) > 0 {
				return opts.writeGroups(cmd, c, options, filters.groupBy)
			}
			if filters.count {
				return opts.writeCount(cmd, c, options)
			}
			result, err := c.Search(cmd.Context(), options)
			if err != nil {
				return err
			}
			if opts.json {
				return opts.write(cmd.OutOrStdout(), result, "")
			}
			rows := make([][]string, 0, len(result.Documents))
			for _, doc := range result.Documents {
				rows = append(rows, columns.row(doc.Frontmatter, doc.Score))
			}
			w := cmd.OutOrStdout()
			return writeTerminal(w, documentTable(w, rows, result.Diagnostics, result.HasMore, "matches", columns.headers...))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Maximum matching documents; 0 returns all")
	cmd.Flags().BoolVar(&literal, "literal", false, "Match a literal case-insensitive substring instead of ranked full text")
	cmd.Flags().BoolVar(&semantic, "semantic", false, "Rank by embedding similarity (requires opt-in configuration and API credentials)")
	cmd.Flags().Float64Var(&minScore, "min-score", collection.DefaultSemanticMinScore, "Minimum cosine similarity, inclusive, from -1 to 1 (requires --semantic; -1 includes all scores)")
	cmd.Flags().BoolVar(&withBody, "with-body", false, "Include Markdown bodies in JSON matches (requires --json)")
	filters.bind(cmd)
	return cmd
}

func parseSearchFilters(filters []string) (map[string]any, error) {
	data := map[string]any{}
	for _, filter := range filters {
		key, raw, ok := strings.Cut(filter, "=")
		if !ok || key == "" {
			return nil, fmt.Errorf("--filter must be KEY=VALUE with a nonempty data field name")
		}
		if _, exists := data[key]; exists {
			return nil, fmt.Errorf("duplicate --filter key %q", key)
		}
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
		if err != nil {
			if strings.HasPrefix(raw, `"`) || strings.HasPrefix(raw, "[") || strings.HasPrefix(raw, "{") {
				return nil, fmt.Errorf("invalid JSON value for --filter %q: %w", key, err)
			}
			value = raw
		}
		data[key] = value
	}
	return data, nil
}
