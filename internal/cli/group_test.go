package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hmans/means/collection"
)

func TestGroupByCLI(t *testing.T) {
	path := t.TempDir()
	writeTUIApp(t, path, `views: [{title: Open, filter: data.open, sort: [-data.status]}]`)
	for id, fields := range map[string]string{
		"one": "open: true, status: a", "two": "open: true, status: b",
		"three": "open: true, status: b", "four": "open: false, status: c",
	} {
		source := "---\nid: " + id + "\ntitle: Shared\ndata: {" + fields + "}\n---\nNeedle"
		if err := os.WriteFile(filepath.Join(path, id+".md"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(path, "broken.md"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, base := range [][]string{{"list", "--offset", "7"}, {"search", "needle"}, {"search", "needle", "--literal"}, {"search"}} {
		run := func(extra ...string) string {
			t.Helper()
			var out, stderr bytes.Buffer
			args := append(append([]string{}, base...), "--path", path, "--view", "Open", "--limit", "1")
			if err := Execute(append(args, extra...), nil, &out, &stderr, "test"); err != nil || stderr.Len() != 0 {
				t.Fatalf("%v %v: %v %s", base, extra, err, &stderr)
			}
			return out.String()
		}
		text := strings.Join(strings.Fields(run("--group-by", "status")), " ")
		if !strings.Contains(text, "VALUE COUNT") || !strings.Contains(text, "a 1 │ │ b 2") || !strings.Contains(text, "broken.md") {
			t.Fatal(text)
		}
		var result collection.GroupResult
		out := run("--group-by", "@title", "--count", "--json", "--where", `data.status == "b"`)
		if json.Unmarshal([]byte(out), &result) != nil || result.Count != 2 || len(result.Groups) != 1 || result.Groups[0].Value != "Shared" || result.Groups[0].Count != 2 || len(result.Diagnostics) != 1 {
			t.Fatal(out)
		}
		empty := run("--group-by", "status", "--json", "--filter", "status=absent")
		if !strings.Contains(empty, `"groups": []`) || !strings.Contains(empty, `"count": 0`) {
			t.Fatal(empty)
		}
	}
	for _, fields := range [][]string{{""}, {"@bad"}, {"-status"}, {"a..b"}, {"a,b"}, {"a", "--group-by", "b"}} {
		var out, stderr bytes.Buffer
		if err := Execute(append([]string{"list", "--path", path, "--group-by"}, fields...), nil, &out, &stderr, "test"); err == nil || !strings.Contains(stderr.String(), "--group-by") || out.Len() != 0 {
			t.Errorf("accepted %v: %s %s", fields, &out, &stderr)
		}
	}
}
