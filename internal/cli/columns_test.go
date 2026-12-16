package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListAndSearchColumns(t *testing.T) {
	path := t.TempDir()
	writeTUIApp(t, path, `views:
  - title: Work
    filter: data.status == "open"
    columns: [title, data.status, data.owner.name]
  - title: Custom
    columns: [title, id, data.status]
  - title: Default`)
	for name, source := range map[string]string{
		"first.md":  "---\nid: doc1\ntitle: Example\ndata: {status: open, owner.name: literal, owner: {name: Ada}, title: Label, tags: [one, two], count: 9007199254740993, empty: null}\n---\nbody",
		"second.md": "---\nid: doc2\ntitle: Hidden\ndata: {status: closed}\n---\nbody",
		"broken.md": "broken",
	} {
		if err := os.WriteFile(filepath.Join(path, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, base := range [][]string{{"list"}, {"search"}, {"search", "body", "--literal"}, {"search", "body"}} {
		run := func(args ...string) string {
			t.Helper()
			var out, stderr bytes.Buffer
			cmd := append(append([]string{}, base...), "--path", path)
			if err := Execute(append(cmd, args...), nil, &out, &stderr, "test"); err != nil {
				t.Fatalf("%v %v: %v %s", base, args, err, &stderr)
			}
			return out.String()
		}
		check := func(output string, want ...string) {
			t.Helper()
			text := strings.Join(strings.Fields(output), " ")
			for _, part := range want {
				if !strings.Contains(text, part) {
					t.Fatalf("%v: missing %q in %s", base, part, output)
				}
			}
		}
		check(run("--view", "Default", "--limit", "1"), "ID TITLE", "Diagnostics", "More ")
		view := run("--view", "Work")
		check(view, "ID TITLE STATUS OWNER.NAME", "doc1 Example open literal", "broken.md")
		if strings.Contains(view, "Hidden") {
			t.Fatalf("unexpected filtered document: %s", view)
		}
		custom := run("--view", "Custom")
		check(custom, "TITLE ID STATUS", "Example doc1 open")
		if strings.Count(custom, "doc1") != 1 {
			t.Fatalf("duplicate ID: %s", custom)
		}
		override := run("--view", "Work", "--columns", " @title , status ")
		check(override, "TITLE STATUS", "Example open")
		if strings.Contains(override, "doc1") {
			t.Fatalf("unexpected ID with explicit columns: %s", override)
		}
		check(run("--view", "Work", "--columns", "owner.name,@id", "--columns", "title,@title"), "OWNER.NAME ID DATA.TITLE TITLE", "Ada doc1 Label Example")
		check(run("--view", "Work", "--columns", "tags,count,empty,missing,@created_at,@updated_at"), `["one","two"] 9007199254740993 — — — —`)
		if run("--view", "Work", "--json", "--with-body") != run("--view", "Work", "--json", "--with-body", "--columns", "status") {
			t.Fatalf("%v: columns changed JSON output", base)
		}
	}
}

func TestInvalidColumns(t *testing.T) {
	c := tuiTestCollection(t)
	for _, command := range []string{"list", "search"} {
		for _, fields := range []string{"", "@unknown", "a..b", "status,", "status,  ,type", "-@id", "status\nname"} {
			var out, stderr bytes.Buffer
			err := Execute([]string{command, "--path", c.Path(), "--columns", fields}, nil, &out, &stderr, "test")
			if err == nil || !strings.Contains(stderr.String(), "--columns") || out.Len() != 0 {
				t.Errorf("%s --columns %q: %v %s %s", command, fields, err, &out, &stderr)
			}
		}
	}
}
