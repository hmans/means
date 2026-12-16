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
		Long: `Find documents by words in the title or body. All words must match.
Omit the query to filter documents without a text search.

Search modes
  Full-text results rank by relevance. --literal matches a case-insensitive
  substring. --semantic requires a query and configured embeddings. It sends
  the query to the provider and skips missing or stale vectors. Run embed
  to refresh vectors. --min-score applies only to semantic search.
  --literal and --semantic are mutually exclusive.

` + matchFiltersHelp + `

` + matchFieldsHelp + `
  --sort replaces the default order after filtering and --min-score.
  Sort ties keep relevance order in ranked searches. ID breaks ties in
  other modes.

` + matchColumnsHelp + `
  Semantic tables always include SCORE.

Matches
  --limit defaults to 20. Use 0 for all matches. Counts and groups respect
  --min-score. JSON document results include excerpts for text matches.

` + matchResultsHelp,
		Example: `  means search schema --path ./issues --json
  means search openai --semantic --min-score 0.3 --path ./issues
  means search "deployment timeout" --literal --path ./memory --json
  means search --path ./issues --filter priority=normal --filter type=feature --json
  means search --after @created_at=2026-10-01T00:00:00Z --before @created_at=2026-11-01T00:00:00Z --json
  means search memory --filter 'tags=["important"]' --limit 0 --json
  means search timeout --view "Open work" --path ./issues
  means search schema --path ./issues --columns @title,status,@updated_at
  means search timeout --sort -@created_at --path ./memory
  means search --where 'created_at != nil and date(created_at) > now() - duration("168h")' --json
  means search schema --path ./issues --count
  means search schema --group-by status --path ./issues`,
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
			c = c.WithEmbeddingProgress(opts.embeddingProgress(cmd))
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
