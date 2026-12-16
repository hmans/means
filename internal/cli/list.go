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
		Long: `List documents in filename order unless a view or --sort sets the order.
Use show <id> to read a result and doctor to check the schema.

` + matchFiltersHelp + `

` + matchFieldsHelp + `
  Mixed types sort as booleans, numbers, strings, arrays, then objects.
  ID breaks ties.

Pages
  Filters and sorting apply before --offset (default 0) and --limit
  (default 20). Both must be nonnegative. Use --limit 0 for all remaining
  matches. has_more indicates more valid matches after the current page.
  Each call scans current files, so changes between calls can shift pages.
  Scans skip hidden paths, symlinks and nested collections.

` + matchResultsHelp,
		Example: `  means list --path ./memory --json
  means list --path ./memory --offset 20 --limit 20 --json
  means list --path ./memory --limit 0 --json
  means list --path ./issues --where 'data.status in ["todo", "in_progress"]' --json
  means list --path ./issues --view "Open work" --json
  means list --path ./issues --view "Open work" --columns @id,@title,status,priority
  means list --path ./issues --sort status,-@updated_at,@title
  means list --view "Open work" --path ./issues --count
  means list --view "Open work" --group-by priority --path ./issues`,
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
