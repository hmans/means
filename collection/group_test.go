package collection

import (
	"context"
	"encoding/json"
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
