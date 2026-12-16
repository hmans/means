package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hmans/means/collection"
	"github.com/spf13/cobra"
)

const matchFiltersHelp = `Filters and views
  Filters combine with AND. --filter KEY=VALUE matches a direct data key.
  Values can be strings or JSON. Quote JSON in the shell. Objects match
  supplied keys recursively. Arrays match in full. Missing keys never match.
  Datetime flags take RFC 3339 values with offsets. Use --on-or-before or
  --on-or-after to include the boundary.
  --view TITLE applies a MEANS.md view by exact title. Use info --json to
  list views. Unknown titles fail and list the available views.
  --where takes an Expr condition over id, title, created_at, updated_at,
  body, data and now(). Guard optional fields with ?? or != nil. Invalid
  expressions, runtime errors and non-boolean results fail the command.
  View filters follow the same rules. The TUI disables views with invalid
  expressions and skips documents with evaluation errors. See Diagnostics
  in the TUI for details.
  Expr uses int64 for integers and float64 for other numbers. See docs/guide.md.`

const matchFieldsHelp = `Fields and sorting
  --sort, --columns and --group-by take data paths. Dots in owner.name
  select a nested field.
  Use @id, @title, @created_at or @updated_at for document fields.
  For example, title selects data.title and @title selects the document title.
  Separate keys with commas or repeat --sort or --columns.
  --sort overrides the view order. Prefix a sort key with - to descend.
  Schema enums use declaration order. Missing and null values sort last.
  Mixed types sort as booleans, numbers, strings, arrays, then objects.`

const matchColumnsHelp = `Table columns
  Tables show ID and title by default. With --view, the CLI uses the view's
  columns and prepends ID if absent. --columns replaces the selection,
  including ID. Quote lists with spaces, as in --columns "@title, status".
  Missing and null values show as a dash. Columns do not change JSON.`

const matchResultsHelp = `Results
  Documents   --json returns documents, diagnostics and has_more. Add
              --with-body to include bodies. Hashes are omitted.
  --count     Print the total before pagination and send diagnostics to
              stderr. JSON returns only count and diagnostics.
  --group-by  Count matches per value of one field. This implies --count.
              Text shows a table followed by diagnostics. JSON returns
              count, groups (value and count) and diagnostics.

Groups follow ascending field order, including schema enums. Missing and null
share the last group. Arrays and objects count as whole values. Document sort
does not change groups. Both count modes still validate --columns and
--with-body but ignore them for output. --with-body requires --json.

Malformed documents and duplicate IDs appear in diagnostics on every page.
The command exits 0 even with file diagnostics or no matches. Invalid arguments
and collection errors exit 1.`

type filterFlags struct {
	exact    []string
	datetime map[string]*[]string
	where    string
	view     string
	sort     []string
	columns  []string
	count    bool
	groupBy  []string
}

func (f *filterFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&f.groupBy, "group-by", nil, "Count matches by one data path, @id, @title, @created_at or @updated_at")
	cmd.Flags().BoolVar(&f.count, "count", false, "Count all matches before pagination and omit documents")
	cmd.Flags().StringArrayVar(&f.exact, "filter", nil, "Match a data field as KEY=VALUE (repeatable; values may be JSON)")
	cmd.Flags().StringVar(&f.view, "view", "", "Apply the filter, default sort and table columns of a MEANS.md app.views entry by exact title (see info --json)")
	cmd.Flags().StringVar(&f.where, "where", "", "Match an Expr boolean expression over id, title, created_at, updated_at, body, data, and now()")
	cmd.Flags().StringSliceVar(&f.sort, "sort", nil, "Sort by a data field, @id, @title, @created_at or @updated_at; - descends (comma-separated or repeatable)")
	cmd.Flags().StringArrayVar(&f.columns, "columns", nil, "Override table columns with data paths, @id, @title, @created_at or @updated_at (comma-separated or repeatable)")
	f.datetime = map[string]*[]string{}
	for _, flag := range []string{"before", "after", "on-or-before", "on-or-after"} {
		f.datetime[flag] = cmd.Flags().StringArray(flag, nil, "Compare @created_at, @updated_at or a data key as KEY=TIMESTAMP (RFC 3339; repeatable)")
	}
}

func (f *filterFlags) parse() (collection.SearchOptions, error) {
	exact, err := parseSearchFilters(f.exact)
	if err != nil {
		return collection.SearchOptions{}, err
	}
	var datetime []collection.DateTimeFilter
	for _, flag := range []string{"before", "after", "on-or-before", "on-or-after"} {
		for _, raw := range *f.datetime[flag] {
			field, value, ok := strings.Cut(raw, "=")
			if !ok || field == "" {
				return collection.SearchOptions{}, fmt.Errorf("--%s must be KEY=TIMESTAMP with @created_at, @updated_at or a nonempty data key", flag)
			}
			datetime = append(datetime, collection.DateTimeFilter{Field: field, Op: strings.ReplaceAll(flag, "-", "_"), Value: value})
		}
	}
	opts := collection.SearchOptions{Filter: exact, DateTime: datetime, Where: f.where, View: f.view}
	for _, raw := range f.sort {
		// CLI keys are relative to data. Views and the Go API use frontmatter paths.
		key, descending := strings.CutPrefix(raw, "-")
		key, ok := cliField(key)
		if !ok {
			return collection.SearchOptions{}, fmt.Errorf("invalid sort key %q: use a data field, @id, @title, @created_at or @updated_at", raw)
		}
		if descending {
			key = "-" + key
		}
		opts.Sort = append(opts.Sort, key)
	}
	return opts, nil
}

func cliField(key string) (string, bool) {
	switch key {
	case "@id", "@title", "@created_at", "@updated_at":
		return key[1:], true
	}
	if strings.HasPrefix(key, "@") || slices.Contains(strings.Split(key, "."), "") {
		return "", false
	}
	return "data." + key, true
}
