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

func TestCount(t *testing.T) {
	path := t.TempDir()
	writeTUIApp(t, path, `views:
  - title: Open
    filter: data.open
    sort: [-title]`)
	for id, fields := range map[string]string{
		"first":  "open: true, priority: high",
		"second": "open: true, priority: high",
		"third":  "open: true, priority: low",
		"fourth": "open: false, priority: high",
	} {
		source := "---\nid: " + id + "\ntitle: " + id + "\ndata: {" + fields + "}\n---\nNeedle needle"
		if err := os.WriteFile(filepath.Join(path, id+".md"), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, base := range [][]string{{"list", "--offset", "10"}, {"search"}, {"search", "needle"}, {"search", "needle", "--literal"}} {
		args := append(base, "--count", "--path", path, "--view", "Open", "--filter", "priority=high", "--where", "body contains 'needle'", "--limit", "1")
		var out, stderr bytes.Buffer
		if err := Execute(args, nil, &out, &stderr, "test"); err != nil || out.String() != "2\n" || stderr.Len() != 0 {
			t.Fatalf("%v: %v stdout=%q stderr=%q", args, err, out.String(), stderr.String())
		}
	}
	if err := os.WriteFile(filepath.Join(path, "broken.md"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, base := range [][]string{{"list", "--filter", "priority=absent"}, {"search", "absent"}} {
		args := append(base, "--count", "--path", path)
		var out, stderr bytes.Buffer
		if err := Execute(args, nil, &out, &stderr, "test"); err != nil || out.String() != "0\n" || !strings.Contains(stderr.String(), "broken.md") {
			t.Fatalf("%v: %v stdout=%q stderr=%q", args, err, out.String(), stderr.String())
		}
		out.Reset()
		stderr.Reset()
		if err := Execute(append(args, "--json"), nil, &out, &stderr, "test"); err != nil || stderr.Len() != 0 {
			t.Fatalf("%v: %v %s", args, err, &stderr)
		}
		var result collection.CountResult
		var fields map[string]any
		if json.Unmarshal(out.Bytes(), &fields) != nil || len(fields) != 2 || fields["count"] != float64(0) ||
			json.Unmarshal(out.Bytes(), &result) != nil || len(result.Diagnostics) != 1 || result.Diagnostics[0].Path != "broken.md" {
			t.Fatalf("unexpected count response: %s", &out)
		}
	}
}
