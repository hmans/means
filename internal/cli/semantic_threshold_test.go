package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hmans/means/collection"
)

func TestSemanticThresholdCLI(t *testing.T) {
	var query atomic.Bool
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if query.Load() {
			w.Write([]byte(`{"data":[{"index":0,"embedding":[0,1]}]}`))
		} else {
			w.Write([]byte(`{"data":[{"index":0,"embedding":[1,0]}]}`))
		}
	}))
	defer api.Close()
	t.Setenv("MEANS_EMBEDDING_BASE_URL", api.URL)
	t.Setenv("MEANS_EMBEDDING_API_KEY", "test")
	c, err := embeddingTestCollection(t, t.TempDir(), "{provider: openai, dimensions: 2}")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Create(context.Background(), collection.CreateOptions{Title: "document", Body: ""}); err != nil {
		t.Fatal(err)
	}
	query.Store(true)
	for _, tt := range []struct {
		args  []string
		count int
	}{
		{nil, 0}, {[]string{"--min-score", "0"}, 1}, {[]string{"--min-score", "-1"}, 1},
	} {
		var out, stderr bytes.Buffer
		args := append([]string{"search", "query", "--semantic", "--path", c.Path(), "--json"}, tt.args...)
		if err := Execute(args, nil, &out, &stderr, "test"); err != nil {
			t.Fatal(err)
		}
		var result collection.SearchResult
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || len(result.Documents) != tt.count {
			t.Fatalf("result: %s %v", out.String(), err)
		}
		out.Reset()
		var count collection.CountResult
		if err := Execute(append(args, "--count"), nil, &out, &stderr, "test"); err != nil || json.Unmarshal(out.Bytes(), &count) != nil || count.Count != tt.count {
			t.Fatalf("semantic count: %s %v", &out, err)
		}
		out.Reset()
		var grouped collection.GroupResult
		if err := Execute(append(args, "--group-by", "@title"), nil, &out, &stderr, "test"); err != nil || json.Unmarshal(out.Bytes(), &grouped) != nil || grouped.Count != tt.count || len(grouped.Groups) != tt.count {
			t.Fatalf("semantic groups: %s %v", &out, err)
		}
	}
	var out, stderr bytes.Buffer
	if err := Execute([]string{"search", "query", "--semantic", "--min-score", "0", "--path", c.Path()}, nil, &out, &stderr, "test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "SCORE") || !strings.Contains(out.String(), "0.000") || !strings.Contains(out.String(), "document") {
		t.Fatal(out.String())
	}
	out.Reset()
	if err := Execute([]string{"search", "query", "--semantic", "--min-score", "0", "--path", c.Path(), "--columns", "@title,score"}, nil, &out, &stderr, "test"); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(out.String()), " ")
	if !strings.Contains(text, "SCORE TITLE DATA.SCORE") || !strings.Contains(text, "0.000 document —") {
		t.Fatal(out.String())
	}
	for _, args := range [][]string{
		{"--min-score", "0"}, {"--semantic", "--min-score", "NaN"}, {"--semantic", "--min-score", "+Inf"}, {"--semantic", "--min-score", "1.1"},
	} {
		out.Reset()
		stderr.Reset()
		if err := Execute(append([]string{"search", "query", "--path", c.Path(), "--json"}, args...), nil, &out, &stderr, "test"); err == nil || !json.Valid(stderr.Bytes()) {
			t.Fatalf("accepted invalid args: %v %s", args, stderr.String())
		}
	}
}
