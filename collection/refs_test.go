package collection

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestRefs(t *testing.T) {
	ctx := context.Background()
	c, err := Init(t.TempDir(), []byte(refSchema))
	if err != nil {
		t.Fatal(err)
	}
	write := func(path, id, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(c.Path(), path), []byte("---\nid: "+id+"\ntitle: Title "+id+"\ndata: "+data+"\n---\n[[focus]]"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("focus.md", "focus", "{parent: root, blocked_by: [gone, root, dup], a/b: focus, plain: ignored}")
	write("renamed.md", "root", "{plain: focus}")
	write("child.md", "child", "{parent: focus, blocked_by: [focus, focus]}")
	write("another.md", "another", "{parent: focus}")
	write("dup1.md", "dup", "{parent: focus}")
	write("dup2.md", "dup", "{parent: focus}")
	write("invalid.md", "invalid", "null")
	write(".hidden.md", "gone", "{parent: focus}")
	if _, err := Init(filepath.Join(c.Path(), "nested"), []byte(refSchema)); err != nil {
		t.Fatal(err)
	}
	write("nested/other.md", "gone", "{parent: focus}")
	got, err := c.Refs(ctx, "focus")
	if err != nil {
		t.Fatal(err)
	}
	out := []Reference{
		{Field: "/a~1b", ID: "focus", Title: "Title focus"},
		{Field: "/blocked_by/0", ID: "gone", Unresolved: true},
		{Field: "/blocked_by/1", ID: "root", Title: "Title root"},
		{Field: "/blocked_by/2", ID: "dup", Unresolved: true},
		{Field: "/parent", ID: "root", Title: "Title root"},
	}
	in := []Reference{
		{Field: "/a~1b", ID: "focus", Title: "Title focus"},
		{Field: "/blocked_by/0", ID: "child", Title: "Title child"},
		{Field: "/blocked_by/1", ID: "child", Title: "Title child"},
		{Field: "/parent", ID: "another", Title: "Title another"},
		{Field: "/parent", ID: "child", Title: "Title child"},
	}
	if got.ID != "focus" || !reflect.DeepEqual(got.Incoming, in) || !reflect.DeepEqual(got.Outgoing, out) || len(got.Diagnostics) != 3 {
		t.Fatalf("refs: %+v", got)
	}
	for _, id := range []string{"dup", "gone", "invalid", "../outside"} {
		_, err := c.Refs(ctx, id)
		if err == nil || id == "dup" && !errors.Is(err, ErrDuplicateID) || id == "gone" && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("refs %s: %v", id, err)
		}
	}
	if _, err := os.Stat(filepath.Join(c.Path(), ".means")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected cache: %v", err)
	}
}

func TestRefsArrayOrder(t *testing.T) {
	ctx := context.Background()
	c, err := Init(t.TempDir(), []byte(refSchema))
	if err != nil {
		t.Fatal(err)
	}
	target, err := c.Create(ctx, CreateOptions{Title: "Target"})
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]any, 12)
	for i := range ids {
		ids[i] = target.ID
	}
	source, err := c.Create(ctx, CreateOptions{Title: "Source", Data: map[string]any{"blocked_by": ids}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{source.ID, target.ID} {
		result, err := c.Refs(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		refs := result.Outgoing
		if id == target.ID {
			refs = result.Incoming
		}
		if len(refs) != len(ids) {
			t.Fatalf("got %d links, want %d", len(refs), len(ids))
		}
		for i, ref := range refs {
			if want := "/blocked_by/" + strconv.Itoa(i); ref.Field != want {
				t.Fatalf("got %s, want %s", ref.Field, want)
			}
		}
	}
}

func TestCompareRefFields(t *testing.T) {
	fields := []string{
		"/a", "/a/2/z", "/a/10/a", "/a/", "/a/02", "/a/1b", "/a~1b",
	}
	for i, a := range fields {
		for j, b := range fields {
			got := compareRefFields(a, b)
			if (got < 0) != (i < j) || (got == 0) != (i == j) {
				t.Fatalf("compareRefFields(%q, %q) = %d", a, b, got)
			}
		}
	}
}

func TestRefsWithoutKeyword(t *testing.T) {
	c, err := Init(t.TempDir(), []byte("true"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := c.Create(context.Background(), CreateOptions{Title: "Example", Data: map[string]any{"parent": "missing"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Refs(context.Background(), doc.ID)
	if err != nil || !reflect.DeepEqual(got, &RefsResult{ID: doc.ID, Incoming: []Reference{}, Outgoing: []Reference{}, Diagnostics: []Diagnostic{}}) {
		t.Fatalf("%+v %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Refs(ctx, doc.ID); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRefsRepeatedSchemaPath(t *testing.T) {
	ctx := context.Background()
	c, err := Init(t.TempDir(), []byte(`{"properties":{"parent":{"allOf":[{"x-means-ref":true},{"x-means-ref":true}]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := c.Create(ctx, CreateOptions{Title: "Example", Data: map[string]any{"parent": "missing"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Refs(ctx, doc.ID)
	if err != nil || len(got.Outgoing) != 1 || got.Outgoing[0].Field != "/parent" {
		t.Fatalf("%+v %v", got, err)
	}
}
