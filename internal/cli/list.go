package cli

import (
	"fmt"

	"github.com/hmans/means/collection"
	"github.com/spf13/cobra"
)

func newListCommand(opts *options) *cobra.Command {
	var offset, limit int
	var withBody bool
	var filters filterFlags
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List documents in a table or return metadata as JSON",
		Long: `List documents in filename order. Use --filter KEY=VALUE to select application
data, datetime flags to compare RFC 3339 timestamps, or --where for an Expr
expression (same language as MEANS.md views). --view TITLE applies a MEANS.md
app.views filter and default order by exact title. --sort overrides the view order.
Text tables default to ID and title. When a view specifies columns, the CLI
prepends ID if the view omits it. See info --json for views.
--columns KEY[,KEY...] replaces all columns, including ID. Use data paths
(dots nest) or @id, @title, @created_at, @updated_at. Repeat the flag or
quote lists with spaces, as in --columns "@title, status".
Missing and null values show as a dash. Column selection leaves JSON unchanged.
Filters combine with AND
before --offset (default 0) and --limit (default 20; 0 means all remaining).
--sort KEY[,KEY...] orders by data fields (dots nest) or document fields
@id, @title, @created_at, @updated_at. For example, title sorts by data.title and @title by the document title.
Prefix - to descend. Missing/null values sort last either way;
mixed types order booleans, numbers, strings, arrays, objects; ID breaks ties.
Fields with a schema enum sort in enum order (other values follow).
Offset skips valid matching documents; both values must be zero or greater.
Filter values can be strings or JSON; quote shell arguments containing JSON.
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
For document results, --json includes metadata; --with-body adds bodies. Malformed documents and duplicate
IDs appear in diagnostics regardless of offset or limit.
Use doctor for schema validation. View a result with show <id>.
Standard JSON returns documents, diagnostics, has_more; hashes are omitted. has_more means
valid matches remain after this page. Each call scans current files; changes between
calls can shift pages. Per-document diagnostics still exit 0; collection-level
errors exit 1. Nested MEANS.md directories
are separate collections; hidden paths and symlinks are ignored.`,
		Example: `  means list --view "Open work" --group-by priority --path ./issues
  means list --view "Open work" --path ./issues --count
  means list --path ./memory --json
  means list --path ./memory --offset 20 --limit 20 --json
  means list --path ./memory --limit 0 --json
  means list --path ./issues --where 'data.status in ["todo", "in_progress"]' --json
  means list --path ./issues --view "Open work" --json
  means list --path ./issues --view "Open work" --columns @id,@title,status,priority
  means list --path ./issues --sort status,-@updated_at,@title`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if withBody && !opts.json {
				return fmt.Errorf("--with-body requires --json")
			}
			if limit < 0 {
				return fmt.Errorf("--limit must be zero or greater")
			}
			if offset < 0 {
				return fmt.Errorf("--offset must be zero or greater")
			}
			c, err := opts.loadCollection()
			if err != nil {
				return err
			}
			parsed, err := filters.parse()
			if err != nil {
				return err
			}
			columns, err := filters.tableColumns(c, false)
			if err != nil {
				return err
			}
			if len(filters.groupBy) > 0 {
				return opts.writeGroups(cmd, c, parsed, filters.groupBy)
			}
			if filters.count {
				return opts.writeCount(cmd, c, parsed)
			}
			result, err := c.List(cmd.Context(), collection.ListOptions{Filter: parsed.Filter, DateTime: parsed.DateTime, Where: parsed.Where, View: parsed.View, Sort: parsed.Sort, Offset: offset, Limit: limit, WithBody: withBody})
			if err != nil {
				return err
			}
			if opts.json {
				return opts.write(cmd.OutOrStdout(), result, "")
			}
			rows := make([][]string, 0, len(result.Documents))
			for _, doc := range result.Documents {
				rows = append(rows, columns.row(doc.Frontmatter, nil))
			}
			w := cmd.OutOrStdout()
			return writeTerminal(w, documentTable(w, rows, result.Diagnostics, result.HasMore, "documents", columns.headers...))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Maximum documents to return; 0 returns all remaining matches")
	cmd.Flags().IntVar(&offset, "offset", 0, "Skip this many valid matching documents before applying the limit")
	cmd.Flags().BoolVar(&withBody, "with-body", false, "Include Markdown bodies in JSON documents (requires --json)")
	filters.bind(cmd)
	return cmd
}
