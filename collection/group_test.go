package collection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGroupBy(t *testing.T) {
	ctx := context.Background()
	c := sortTestCollection(t)
	for _, opts := range []SearchOptions{
		{Limit: 1}, {Query: "note", Literal: true, Limit: 1},
		{Query: "note", Limit: 1, Sort: []string{"-id"}},
	} {
		result, err := c.GroupBy(ctx, opts, "data.rank")
		if err != nil {
			t.Fatal(err)
		}
		want := []Group{{true, 1}, {json.Number("9.5"), 1}, {json.Number("10"), 2}, {"two", 1}, {[]any{json.Number("1")}, 1}, {nil, 1}}
		if result.Count != 7 || !reflect.DeepEqual(result.Groups, want) || len(result.Diagnostics) != 0 {
			t.Fatalf("%+v: %+v", opts, result)
		}
		nested, err := c.GroupBy(ctx, opts, "data.meta.at")
		if err != nil || !reflect.DeepEqual(nested.Groups, []Group{{"a", 1}, {"b", 1}, {nil, 5}}) {
			t.Fatalf("nested: %+v %v", nested, err)
		}
	}
	for _, field := range []string{"", "rank", "-title", "data.", "data.a..b", "@id"} {
		if _, err := c.GroupBy(ctx, SearchOptions{}, field); err == nil {
			t.Errorf("accepted %q", field)
		}
	}
}

func TestGroupByValues(t *testing.T) {
	c, err := Init(t.TempDir(), []byte(`{"properties":{"key":{"enum":["z",2,"a"]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for i, data := range []string{
		"key: a", "key: z", "key: 2.0", "key: 2", "key: null", "", "key: '1'", "key: 1", "key: 1.0",
		"key: 9007199254740993", "key: 9007199254740992",
		"key: [a,b]", "key: [b,a]", "key: [a,b]",
		"key: {a: x, b: [1]}", "key: {b: [1.0], a: x}",
	} {
		source := fmt.Sprintf("---\nid: doc%d\ntitle: Test\ndata: {%s}\n---\n", i, data)
		if err := os.WriteFile(filepath.Join(c.Path(), fmt.Sprintf("%02d.md", i)), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := c.GroupBy(context.Background(), SearchOptions{}, "data.key")
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{
		{"z", 1}, {json.Number("2"), 2}, {"a", 1}, {json.Number("1"), 2}, {json.Number("9007199254740992"), 1},
		{json.Number("9007199254740993"), 1}, {"1", 1}, {[]any{"a", "b"}, 2}, {[]any{"b", "a"}, 1},
		{map[string]any{"a": "x", "b": []any{json.Number("1")}}, 2}, {nil, 2},
	}
	if result.Count != 16 || !reflect.DeepEqual(result.Groups, want) {
		t.Fatalf("got %#v, want %#v", result.Groups, want)
	}
}

func TestGroupByRepresentatives(t *testing.T) {
	c, err := Init(t.TempDir(), []byte("true"))
	if err != nil {
		t.Fatal(err)
	}
	// Filename order starts with 1.0, relevance order starts with 1.
	for filename, source := range map[string]string{
		"a.md": "---\nid: a\ntitle: First\ncreated_at: 2026-01-01T01:00:00+01:00\ndata: {n: 1.0, obj: {nested: [1.0]}}\n---\nNeedle",
		"b.md": "---\nid: b\ntitle: Needle\ncreated_at: 2026-01-01T00:00:00Z\ndata: {n: 1, obj: {nested: [1]}}\n---\n",
	} {
		if err := os.WriteFile(filepath.Join(c.Path(), filename), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for field, want := range map[string]any{
		"data.n":   json.Number("1"),
		"data.obj": map[string]any{"nested": []any{json.Number("1")}},
	} {
		for _, query := range []string{"", "needle"} {
			got, err := c.GroupBy(context.Background(), SearchOptions{Query: query}, field)
			if err != nil || !reflect.DeepEqual(got.Groups, []Group{{want, 2}}) {
				t.Errorf("%s query %q: %+v %v", field, query, got, err)
			}
		}
	}
	got, err := c.GroupBy(context.Background(), SearchOptions{}, "created_at")
	want := []Group{{"2026-01-01T00:00:00Z", 1}, {"2026-01-01T01:00:00+01:00", 1}}
	if err != nil || !reflect.DeepEqual(got.Groups, want) {
		t.Fatalf("timestamps: %+v %v", got, err)
	}
}

func TestGroupByWrapsSchemaError(t *testing.T) {
	c := &Collection{schema: json.RawMessage(`{?`)}
	_, err := c.GroupBy(context.Background(), SearchOptions{}, "data.key")
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("lost schema error: %v", err)
	}
}
