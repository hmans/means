package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hmans/means/collection"
	"github.com/spf13/cobra"
)

type filterFlags struct {
	exact    []string
	datetime map[string]*[]string
	where    string
	view     string
	sort     []string
}

func (f *filterFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&f.exact, "filter", nil, "Match a data field as KEY=VALUE (repeatable; values may be JSON)")
	cmd.Flags().StringVar(&f.view, "view", "", "Apply the filter and default sort of a MEANS.md app.views entry by exact title (see info --json)")
	cmd.Flags().StringVar(&f.where, "where", "", "Match an Expr boolean expression over id, title, created_at, updated_at, body, data, and now()")
	cmd.Flags().StringSliceVar(&f.sort, "sort", nil, "Sort by a data field, @id, @title, @created_at or @updated_at; - descends (comma-separated or repeatable)")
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
		switch key {
		case "@id", "@title", "@created_at", "@updated_at":
			key = key[1:]
		default:
			if strings.HasPrefix(key, "@") || slices.Contains(strings.Split(key, "."), "") {
				return collection.SearchOptions{}, fmt.Errorf("invalid sort key %q: use a data field, @id, @title, @created_at or @updated_at", raw)
			}
			key = "data." + key
		}
		if descending {
			key = "-" + key
		}
		opts.Sort = append(opts.Sort, key)
	}
	return opts, nil
}
