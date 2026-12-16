package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hmans/means/collection"
)

type tableColumns struct {
	headers []string
	paths   [][]string
}

func (f *filterFlags) tableColumns(c *collection.Collection, semantic bool) (tableColumns, error) {
	var columns tableColumns
	var keys []string
	for _, group := range f.columns {
		for raw := range strings.SplitSeq(group, ",") {
			raw = strings.TrimSpace(raw)
			key, ok := cliField(raw)
			if !ok || strings.HasPrefix(raw, "-") || terminalCell(raw) != raw {
				return columns, fmt.Errorf("invalid --columns field %q: use a data path, @id, @title, @created_at or @updated_at", raw)
			}
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 && f.view != "" {
		view, err := c.App().View(f.view)
		if err != nil {
			return columns, err
		}
		keys = view.Columns
		if len(keys) > 0 && !slices.Contains(keys, "id") {
			keys = slices.Insert(keys, 0, "id")
		}
	}
	if len(keys) == 0 {
		keys = []string{"id", "title"}
	}
	if semantic {
		pos := 0
		if keys[0] == "id" {
			pos = 1
		}
		keys = slices.Insert(keys, pos, "score")
	}
	for _, key := range keys {
		path := []string{key}
		label := key
		if field, ok := strings.CutPrefix(key, "data."); ok {
			// View columns name a direct key, even when it contains dots.
			path = []string{"data", field}
			if len(f.columns) > 0 {
				path = strings.Split(key, ".")
			}
			switch strings.ToLower(field) {
			case "id", "title", "created_at", "updated_at", "score":
				// Keep the data prefix to distinguish document fields.
			default:
				label = field
			}
		}
		columns.headers = append(columns.headers, terminalCell(strings.ToUpper(label)))
		columns.paths = append(columns.paths, path)
	}
	return columns, nil
}

func (columns tableColumns) row(frontmatter map[string]any, score *float64) []string {
	row := make([]string, len(columns.paths))
	for i, path := range columns.paths {
		if path[0] == "score" {
			row[i] = fmt.Sprintf("%.3f", *score)
			continue
		}
		var value any = frontmatter
		for _, key := range path {
			obj, _ := value.(map[string]any)
			value = obj[key]
		}
		switch {
		case value == nil:
			row[i] = "—"
		case path[0] == "data":
			row[i] = valueLabel(value)
		default:
			row[i] = terminalCell(value.(string))
		}
	}
	return row
}
