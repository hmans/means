package collection

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// AppConfig describes optional collection views. Collection loading does not
// compile view filters; the TUI compiles them with CompileExpression, and List
// and Search apply one by title through their View options.
type AppConfig struct {
	// Views contains experimental named TUI views in configuration order. Nil
	// or empty means no custom views; it does not remove the built-in view.
	Views []AppView `json:"views,omitempty"`
}

// AppView describes one experimental TUI view from MEANS.md. Collection loading
// validates its structure but does not compile or evaluate the filter expression.
type AppView struct {
	// Title is a unique, nonblank, single-line name for the view.
	Title string `json:"title"`
	// Filter is an optional Expr expression; see Expression.
	Filter string `json:"filter,omitempty"`
	// Sort supplies default list and search keys in priority order.
	Sort []string `json:"sort,omitempty"`
	// Columns selects id, title, created_at, updated_at, or data.FIELD columns. An empty list lets the
	// CLI and TUI select their own defaults.
	Columns []string `json:"columns,omitempty"`
}

// View returns the view with exactly this title. Unknown titles fail and list
// the configured titles.
func (a AppConfig) View(title string) (AppView, error) {
	titles := make([]string, len(a.Views))
	for i, view := range a.Views {
		if view.Title == title {
			return view, nil
		}
		titles[i] = strconv.Quote(view.Title)
	}
	if len(titles) == 0 {
		return AppView{}, fmt.Errorf("unknown view %q; MEANS.md defines no app.views", title)
	}
	return AppView{}, fmt.Errorf("unknown view %q; available views: %s", title, strings.Join(titles, ", "))
}

func parseApp(value any) (AppConfig, error) {
	var app AppConfig
	object, ok := value.(map[string]any)
	if !ok {
		return app, fmt.Errorf("app must be an object")
	}
	encoded, _ := json.Marshal(object)
	if len(encoded) > 65536 {
		return app, fmt.Errorf("app exceeds 64 KiB")
	}
	for key := range object {
		if key != "views" {
			return app, fmt.Errorf("unknown app field %q", key)
		}
	}
	if _, exists := object["views"]; !exists {
		return app, nil
	}
	views, ok := object["views"].([]any)
	if !ok || len(views) > 32 {
		return app, fmt.Errorf("app.views must be an array of at most 32 views")
	}
	seen := map[string]bool{"All documents": true}
	for i, raw := range views {
		fields, ok := raw.(map[string]any)
		if !ok {
			return app, fmt.Errorf("app.views[%d] must be an object", i)
		}
		for key := range fields {
			if key != "title" && key != "filter" && key != "columns" && key != "sort" {
				return app, fmt.Errorf("unknown app.views[%d] field %q", i, key)
			}
		}
		view := AppView{}
		view.Title, ok = fields["title"].(string)
		if !ok || view.Title == "" || !appSingleLine(view.Title) || seen[view.Title] {
			return app, fmt.Errorf("app.views[%d] needs a unique, nonblank, single-line title", i)
		}
		seen[view.Title] = true
		if value, exists := fields["filter"]; exists {
			view.Filter, ok = value.(string)
			if !ok {
				return app, fmt.Errorf("app.views[%d].filter must be a string", i)
			}
		}
		if value, exists := fields["sort"]; exists {
			keys, ok := value.([]any)
			if !ok {
				return app, fmt.Errorf("app.views[%d].sort must be an array of strings", i)
			}
			for _, raw := range keys {
				key, ok := raw.(string)
				if !ok {
					return app, fmt.Errorf("app.views[%d].sort keys must be strings", i)
				}
				view.Sort = append(view.Sort, key)
			}
			if _, err := compileSortKeys(view.Sort, nil); err != nil {
				return app, fmt.Errorf("app.views[%d].sort: %w", i, err)
			}
		}
		if value, exists := fields["columns"]; exists {
			columns, ok := value.([]any)
			if !ok || len(columns) > 6 {
				return app, fmt.Errorf("app.views[%d].columns must be an array of at most six fields", i)
			}
			for _, value := range columns {
				column, ok := value.(string)
				if !ok || !appSingleLine(column) || (column != "id" && column != "title" && !isTimestampField(column) && (!strings.HasPrefix(column, "data.") || len(column) == 5)) {
					return app, fmt.Errorf("app.views[%d]: columns must be id, title, created_at, updated_at, or data.FIELD", i)
				}
				view.Columns = append(view.Columns, column)
			}
		}
		app.Views = append(app.Views, view)
	}
	return app, nil
}

func appSingleLine(value string) bool {
	return strings.Join(strings.Fields(value), " ") == value && strings.IndexFunc(value, unicode.IsControl) < 0
}
