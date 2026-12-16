package collection

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSharedWorktreeEmbeddings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git")
	}
	ctx := t.Context()
	api := fakeEmbeddingAPI(t)
	main := embeddingCollection(t)
	// Simulate an existing collection with a pre-sharing cache.
	doc, err := main.create(ctx, map[string]any{"title": "apple"}, "fruit")
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = main.Path()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
	}
	git("init", "-q")
	git("add", "--", "*.md")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "fixture")
	linked := filepath.Join(t.TempDir(), "linked tree")
	git("worktree", "add", "--detach", linked)
	other, err := Load(linked)
	if err != nil {
		t.Fatal(err)
	}
	other = other.WithEmbeddings(main.Embeddings())
	refresh := func(c *Collection) {
		t.Helper()
		if _, err := c.Embed(ctx, EmbedOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	refresh(main)
	check := func(c *Collection, q string, want int) {
		t.Helper()
		hits, err := c.Search(ctx, SearchOptions{Semantic: true, Query: q})
		if err != nil || len(hits.Documents) != want {
			t.Fatalf("%s: %+v %v", q, hits, err)
		}
	}
	check(other, "fruit", 1)
	report, err := other.Doctor(ctx)
	if err != nil || len(report.Warnings) != 0 {
		t.Fatalf("doctor: %+v %v", report, err)
	}
	if _, err := os.Stat(filepath.Join(linked, ".means")); !os.IsNotExist(err) {
		t.Fatalf("read created cache: %v", err)
	}
	refresh(other)
	if len(api.inputs) != 2 || api.inputs[1] != "fruit" {
		t.Fatal(api.inputs)
	}
	changed, err := other.Update(ctx, doc.ID, doc.Hash, Patch{Frontmatter: map[string]any{"title": "motor"}, Body: new("engine")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Delete(ctx, doc.ID, changed.Hash); err != nil {
		t.Fatal(err)
	}
	refresh(other)
	check(other, "machine", 0)
	if err := os.Remove(filepath.Join(main.Path(), ".means", "embeddings.jsonl")); err != nil {
		t.Fatal(err)
	}
	check(main, "fruit", 1)
	before := len(api.inputs)
	if _, err := main.Update(ctx, doc.ID, doc.Hash, Patch{Frontmatter: map[string]any{"title": "motor"}, Body: new("engine")}); err != nil {
		t.Fatal(err)
	}
	if len(api.inputs) != before {
		t.Fatal("did not reuse linked worktree's revision")
	}
	check(main, "machine", 1)
	api.status = 503
	if _, err := main.Embed(ctx, EmbedOptions{Force: true}); err == nil {
		t.Fatal("force reused shared vector")
	}
	api.status = 0
	check(main, "machine", 0)
	before = len(api.inputs)
	refresh(main)
	if len(api.inputs) != before+1 {
		t.Fatal("resume reused pre-force vector")
	}
}

func TestSharedVectorIntegrity(t *testing.T) {
	dir := t.TempDir()
	hash := contentHash("title and body")
	s := embeddingStore{shared: filepath.Join(dir, "vectors"), profile: "first", cfg: &EmbeddingConfig{Dimensions: 2}}
	r := embeddingRecord{Hash: hash, Vector: []float32{1, 0}}
	if err := s.publish(r); err != nil {
		t.Fatal(err)
	}
	s.profile = "second"
	if v, err := s.sharedVector(hash); err != nil || v != nil {
		t.Fatalf("foreign vector %v, %v", v, err)
	}
	s.profile = "first"
	if err := os.WriteFile(filepath.Join(s.shared, hash), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if v, err := s.sharedVector(hash); err != nil || v != nil {
		t.Fatalf("corrupt vector %v, %v", v, err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(s.shared, link); err != nil {
		t.Skip(err)
	}
	s.shared = link
	if _, err := s.sharedVector(hash); err == nil {
		t.Fatal("read through symlink")
	}
	if err := s.publish(r); err == nil {
		t.Fatal("wrote through symlink")
	}
}

func TestSharedCacheFailureKeepsLocalEmbeddings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git")
	}
	ctx := t.Context()
	api := fakeEmbeddingAPI(t)
	c := embeddingCollection(t)
	if err := exec.Command("git", "init", "-q", c.Path()).Run(); err != nil {
		t.Fatal(err)
	}
	s, err := c.embeddingStore()
	if err != nil {
		t.Fatal(err)
	}
	// A regular file in place of the shared directory blocks reads and
	// writes even when tests run with elevated permissions.
	if err := os.WriteFile(s.shared, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	warnings := 0
	c = c.WithEmbeddingProgress(func(msg string) {
		if strings.Contains(msg, "shared embedding cache") {
			warnings++
		}
	})
	doc, err := c.create(ctx, map[string]any{"title": "fruit"}, "apple")
	if err != nil {
		t.Fatal(err)
	}
	if warnings != 1 || len(embeddingRecords(t, c)) != 1 {
		t.Fatalf("create: warnings=%d", warnings)
	}
	if _, err := c.Update(ctx, doc.ID, doc.Hash, Patch{Body: new("apple pie")}); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"car", "boat"} {
		if _, err := c.WithEmbeddings(nil).create(ctx, map[string]any{"title": title}, ""); err != nil {
			t.Fatal(err)
		}
	}
	warnings = 0
	hits, err := c.Search(ctx, SearchOptions{Semantic: true, Query: "fruit"})
	if err != nil || len(hits.Documents) != 1 || hits.Documents[0].ID != doc.ID || warnings != 1 {
		t.Fatalf("search: %+v %v warnings=%d", hits, err, warnings)
	}
	report, err := c.Doctor(ctx)
	if err != nil || !report.Healthy || len(report.Warnings) != 3 || !strings.Contains(report.Warnings[0].Error, "shared embedding cache") {
		t.Fatalf("doctor: %+v %v", report, err)
	}
	warnings = 0
	if _, err := c.Embed(ctx, EmbedOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	if warnings != 1 || len(embeddingRecords(t, c)) != 3 {
		t.Fatalf("forced refresh: warnings=%d", warnings)
	}
	before := len(api.inputs)
	if _, err := c.Embed(ctx, EmbedOptions{}); err != nil {
		t.Fatal(err)
	}
	if len(api.inputs) != before {
		t.Fatal("retried a paid batch")
	}
	if err := os.Remove(s.shared); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Embed(ctx, EmbedOptions{}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(s.shared)
	if err != nil || len(entries) != 3 || len(api.inputs) != before {
		t.Fatalf("recovery: %d entries, %v", len(entries), err)
	}
}
