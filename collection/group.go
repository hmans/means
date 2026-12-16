package collection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strings"
)

// Group counts documents with the same field value. Nil covers missing and null.
type Group struct {
	Value any `json:"value"`
	Count int `json:"count"`
}

// GroupResult reports the total and its breakdown before pagination.
type GroupResult struct {
	Count       int          `json:"count"`
	Groups      []Group      `json:"groups"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// GroupBy counts the same matches as Count, grouped by one ascending sort
// field (id, title, created_at, updated_at or data.FIELD). Each document
// contributes once. Arrays and objects group by their complete JSON value.
// Groups follow field sort order, with missing and null together at the end.
func (c *Collection) GroupBy(ctx context.Context, opts SearchOptions, field string) (*GroupResult, error) {
	keys, err := compileSortKeys([]string{field}, c.schema)
	if err != nil {
		return nil, fmt.Errorf("invalid group_by field %q: %w", field, err)
	}
	if keys[0].descending {
		return nil, fmt.Errorf("invalid group_by field %q: use id, title, created_at, updated_at or data.FIELD", field)
	}
	key := keys[0]
	groups := make(map[string]Group)
	total := 0
	opts.collect = func(frontmatter map[string]any) {
		value, _ := sortValue(frontmatter, key.path)
		id := groupKey(value)
		group := groups[id]
		if group.Count == 0 || preferGroupValue(value, group.Value) {
			group.Value = value
		}
		group.Count++
		groups[id] = group
		total++
	}
	result, err := c.Search(ctx, opts)
	if err != nil {
		return nil, err
	}
	out := &GroupResult{Count: total, Groups: make([]Group, 0, len(groups)), Diagnostics: result.Diagnostics}
	// Match enum entries by the same key as documents, even for 2 vs 2.0.
	missing := groups["null"]
	delete(groups, "null")
	for _, value := range key.enum {
		id := groupKey(value)
		if group, ok := groups[id]; ok {
			out.Groups = append(out.Groups, Group{Value: value, Count: group.Count})
			delete(groups, id)
		}
	}
	key.enum = nil
	ids := slices.SortedFunc(maps.Keys(groups), func(a, b string) int {
		if order := compareKeyValues(key, groups[a].Value, groups[b].Value); order != 0 {
			return order
		}
		// Break ties for compound values and distinct timestamps at one instant.
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		out.Groups = append(out.Groups, groups[id])
	}
	if missing.Count > 0 {
		out.Groups = append(out.Groups, missing)
	}
	return out, nil
}

// Equivalent numbers can have different spellings, even inside objects.
// Choose the shortest observed JSON form and break ties by byte order.
func preferGroupValue(candidate, current any) bool {
	if reflect.DeepEqual(candidate, current) {
		return false
	}
	a, _ := json.Marshal(candidate) // Document values are JSON-compatible.
	b, _ := json.Marshal(current)
	return len(a) < len(b) || (len(a) == len(b) && bytes.Compare(a, b) < 0)
}

// Use JSON delimiters and quoted strings to keep types distinct. Normalize
// numbers even inside arrays and objects, so 1 and 1.0 share a group.
func groupKey(value any) string {
	var b strings.Builder
	writeGroupKey(&b, value)
	return b.String()
}

func writeGroupKey(b *strings.Builder, value any) {
	switch v := value.(type) {
	case []any:
		b.WriteByte('[')
		for _, item := range v {
			writeGroupKey(b, item)
			b.WriteByte(',')
		}
		b.WriteByte(']')
		return
	case map[string]any:
		b.WriteByte('{')
		for _, key := range slices.Sorted(maps.Keys(v)) {
			writeGroupKey(b, key)
			b.WriteByte(':')
			writeGroupKey(b, v[key])
			b.WriteByte(',')
		}
		b.WriteByte('}')
		return
	case json.Number:
		if r, ok := new(big.Rat).SetString(v.String()); ok {
			b.WriteString(r.RatString())
			return
		}
	}
	data, _ := json.Marshal(value) // Remaining document values are JSON scalars.
	b.Write(data)
}
