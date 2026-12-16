package collection

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

// WithEmbeddings copies host settings without changing collection files. Nil
// disables embeddings. Settings are validated and defaulted when used.
// The original Collection is unchanged. Call EmbeddingConfig.WithDefaults first
// to check settings immediately. Embeddings returns the attached settings, which
// can still have zero-value defaults rather than their resolved values.
func (c *Collection) WithEmbeddings(cfg *EmbeddingConfig) *Collection {
	copy := *c
	copy.embeddings = nil
	if cfg != nil {
		settings := *cfg
		copy.embeddings = &settings
	}
	return &copy
}

// Embeddings returns a copy of the attached host settings, or nil if disabled.
func (c *Collection) Embeddings() *EmbeddingConfig {
	if c.embeddings == nil {
		return nil
	}
	cfg := *c.embeddings
	return &cfg
}

// The input version is part of the cache identity. Do not include IDs or file
// formatting: renames and unrelated application-data edits reuse paid vectors.
func embeddingInput(frontmatter map[string]any, body string) string {
	return "Title: " + frontmatter["title"].(string) + "\n\n" + body
}

type embeddingRecord struct {
	ID     string    `json:"id"`
	Hash   string    `json:"input_sha256"`
	Vector []float32 `json:"vector"`
}

type embeddingHeader struct {
	Rebuilding bool   `json:"rebuilding,omitempty"`
	Version    int    `json:"version"`
	Profile    string `json:"profile_sha256"`
	Hash       string `json:"records_sha256"`
}

type embeddingStore struct {
	shared string
	// A failed forced refresh must resume without importing old shared vectors.
	rebuilding bool
	progress   func(string)
	generated  int
	ctx        context.Context
	cfg        *EmbeddingConfig
	endpoint   string
	filename   string
	profile    string
	lock       *flock.Flock
	records    map[string]embeddingRecord
	dirty      bool
	// foreign marks an intact cache written under another profile. Its vectors
	// are unusable here, but only Embed may replace them.
	foreign bool
}

func (s *embeddingStore) report(format string, args ...any) {
	if s.progress != nil {
		s.progress(fmt.Sprintf(format, args...))
	}
}

func (s *embeddingStore) close() {
	if s != nil {
		_ = s.lock.Unlock()
	}
}

// Acquire before reading a document for mutation. Only opted-in collections
// take this lock. External editors remain outside the lock, as with other writes.
func (c *Collection) openEmbeddings() (*embeddingStore, error) {
	s, err := c.embeddingStore()
	if s == nil || err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(s.filename), 0o700); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(filepath.Dir(s.filename), "embeddings.lock")
	if err := embeddingRegularFile(lockPath); err != nil {
		return nil, err
	}
	s.lock, err = tryLock(s.ctx, lockPath, "embeddings", "embeddings are busy; retry after the current operation finishes")
	if err != nil {
		return nil, err
	}
	if err := s.load(); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

// embeddingStore resolves the configured profile without locking or loading the
// cache. It returns nil when embeddings are disabled.
func (c *Collection) embeddingStore() (*embeddingStore, error) {
	cfg := c.Embeddings()
	if cfg == nil {
		return nil, nil
	}
	resolved, err := cfg.WithDefaults()
	if err != nil {
		return nil, err
	}
	cfg = &resolved
	operationContext := c.ctx
	if operationContext == nil {
		operationContext = context.Background()
	}
	endpoint := strings.TrimRight(os.Getenv("MEANS_EMBEDDING_BASE_URL"), "/")
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1"
		if cfg.Provider == "openrouter" {
			endpoint = "https://openrouter.ai/api/v1"
		}
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("MEANS_EMBEDDING_BASE_URL must be an HTTP(S) base URL without credentials, query, or fragment")
	}
	cache := filepath.Join(c.path, ".means")
	if stat, err := os.Lstat(cache); err == nil && (!stat.IsDir() || stat.Mode()&os.ModeSymlink != 0) {
		return nil, fmt.Errorf(".means must be a directory, not a symlink")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	profile, _ := json.Marshal(struct {
		Version  int
		Config   *EmbeddingConfig
		Endpoint string
	}{1, cfg, endpoint})
	profileHash := contentHash(string(profile))
	return &embeddingStore{
		shared: sharedEmbeddingDir(operationContext, c.path, profileHash),
		ctx:    operationContext, cfg: cfg, endpoint: endpoint,
		filename: filepath.Join(cache, "embeddings.jsonl"),
		profile:  profileHash, records: map[string]embeddingRecord{}, progress: c.embeddingProgress,
	}, nil
}

func embeddingRegularFile(filename string) error {
	stat, err := os.Lstat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !stat.Mode().IsRegular() {
		return fmt.Errorf("embedding cache path %q must be a regular file", filename)
	}
	return nil
}

func (s *embeddingStore) load() error {
	if err := embeddingRegularFile(s.filename); err != nil {
		return err
	}
	data, err := os.ReadFile(s.filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	header, records, ok := bytes.Cut(data, []byte("\n"))
	var h embeddingHeader
	// Missing, obsolete, and corrupt derived data can be regenerated. Never
	// treat filesystem errors as corruption or discard a readable valid prefix.
	if !ok || json.Unmarshal(header, &h) != nil || h.Version != 1 || h.Hash != contentHash(string(records)) {
		s.dirty = true
		return nil
	}
	if h.Profile != s.profile {
		s.dirty = true
		s.foreign = true
		return nil
	}
	decoded := map[string]embeddingRecord{}
	d := json.NewDecoder(bytes.NewReader(records))
	for {
		var r embeddingRecord
		err := d.Decode(&r)
		if err == io.EOF {
			s.records = decoded
			s.rebuilding = h.Rebuilding
			return nil
		}
		if err != nil || validateDocumentID(r.ID) != nil || !validHash.MatchString(r.Hash) || !validVector(r.Vector, s.cfg.Dimensions) {
			s.dirty = true
			return nil
		}
		if _, exists := decoded[r.ID]; exists {
			s.dirty = true
			return nil
		}
		decoded[r.ID] = r
	}
}

func validVector(vector []float32, dimensions int) bool {
	if len(vector) != dimensions {
		return false
	}
	var norm float64
	for _, value := range vector {
		v := float64(value)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
		norm += v * v
	}
	return norm > 0
}

func (s *embeddingStore) save() error {
	if s == nil || !s.dirty || s.foreign {
		return nil
	}
	if err := embeddingRegularFile(s.filename); err != nil {
		return err
	}
	ids := make([]string, 0, len(s.records))
	for id := range s.records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var records, output bytes.Buffer
	for _, id := range ids {
		if err := json.NewEncoder(&records).Encode(s.records[id]); err != nil {
			return err
		}
	}
	if err := json.NewEncoder(&output).Encode(embeddingHeader{Version: 1, Profile: s.profile, Hash: contentHash(records.String()), Rebuilding: s.rebuilding}); err != nil {
		return err
	}
	output.Write(records.Bytes())
	f, err := os.CreateTemp(filepath.Dir(s.filename), ".embeddings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(output.Bytes())
	if writeErr == nil {
		writeErr = f.Sync()
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), s.filename); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *embeddingStore) upsert(id string, frontmatter map[string]any, body string) error {
	if s == nil {
		return nil
	}
	if s.foreign {
		// Storing this vector would replace the other profile's cache, so skip
		// the paid request too. Embed generates it later.
		s.report("Stored embeddings use a different profile; document %q is not embedded until the next embed", id)
		return nil
	}
	input := embeddingInput(frontmatter, body)
	hash := contentHash(input)
	if ok, err := s.reuse(id, hash, false); err != nil || ok {
		return err
	}
	s.report("Embedding document %q using %s (%s)", id, s.cfg.Model, s.cfg.Provider)
	vector, err := s.embed(input)
	if err != nil {
		return err
	}
	s.records[id] = embeddingRecord{id, hash, vector}
	if err := s.publish(s.records[id]); err != nil {
		return err
	}
	s.generated++
	s.dirty = true
	return nil
}

func (s *embeddingStore) remove(id string) error {
	if s == nil {
		return nil
	}
	if _, exists := s.records[id]; exists {
		delete(s.records, id)
		s.dirty = true
	}
	return s.save()
}

func embeddingAPIKey(provider string) (string, error) {
	if key := os.Getenv("MEANS_EMBEDDING_API_KEY"); key != "" {
		return key, nil
	}
	variable := "OPENAI_API_KEY"
	if provider == "openrouter" {
		variable = "OPENROUTER_API_KEY"
	}
	if key := os.Getenv(variable); key != "" {
		return key, nil
	}
	return "", fmt.Errorf("embeddings require %s or MEANS_EMBEDDING_API_KEY", variable)
}

func (s *embeddingStore) embed(input string) ([]float32, error) {
	vectors, err := s.embedBatch([]string{input})
	if err != nil {
		return nil, err
	}
	return vectors[0], nil
}

// 32 valid inputs of at most 8192 tokens stay below the API's 300,000-token
// request limit. Over-limit individual inputs still fail without truncation.
const embeddingBatchSize = 32

func (s *embeddingStore) embedBatch(inputs []string) ([][]float32, error) {
	if len(inputs) == 0 || len(inputs) > embeddingBatchSize {
		return nil, fmt.Errorf("embedding batch must contain 1 to %d inputs", embeddingBatchSize)
	}
	key, err := embeddingAPIKey(s.cfg.Provider)
	if err != nil {
		return nil, err
	}
	var input any = inputs
	if len(inputs) == 1 {
		input = inputs[0]
	}
	payload, err := json.Marshal(map[string]any{"model": s.cfg.Model, "dimensions": s.cfg.Dimensions, "encoding_format": "float", "input": input})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(s.ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint+"/embeddings", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		// Provider error bodies can echo document contents or credentials.
		return nil, fmt.Errorf("embedding endpoint returned HTTP %d; check credentials, model, input length, quota, and provider availability", response.StatusCode)
	}
	maxResponse := int64(len(inputs)) * 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return nil, fmt.Errorf("read embedding response: %w", err)
	}
	if int64(len(data)) > maxResponse {
		return nil, fmt.Errorf("embedding response exceeds %d MiB", len(inputs))
	}
	var result struct {
		Data []struct {
			Index     *int      `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("invalid embedding response JSON")
	}
	if len(result.Data) != len(inputs) {
		return nil, fmt.Errorf("embedding response contains %d vectors; expected %d", len(result.Data), len(inputs))
	}
	vectors := make([][]float32, len(inputs))
	for _, item := range result.Data {
		if item.Index == nil || *item.Index < 0 || *item.Index >= len(inputs) {
			return nil, fmt.Errorf("embedding response has a missing or out-of-range index")
		}
		if vectors[*item.Index] != nil {
			return nil, fmt.Errorf("embedding response has duplicate index %d", *item.Index)
		}
		if !validVector(item.Embedding, s.cfg.Dimensions) {
			return nil, fmt.Errorf("embedding response must contain finite, nonzero vectors with %d dimensions", s.cfg.Dimensions)
		}
		vectors[*item.Index] = item.Embedding
	}
	return vectors, nil
}

// EmbedOptions controls an explicit embedding cache refresh.
type EmbedOptions struct {
	// Force clears cached vectors before regenerating all valid visible
	// documents. This can incur fresh API charges. If rebuilding fails, only
	// batches completed in this run remain; a normal Embed call resumes them.
	Force bool
}

// Embed refreshes derived vectors without changing Markdown. It also prunes
// deleted, malformed, duplicate, and newly nested documents. Successful batches
// remain cached if a later batch fails; Force discards previous vectors first.
// It requires WithEmbeddings settings and provider credentials when vectors need
// generation. Each vector embeds title plus exact body; data is not embedded.
// The result lists all valid documents with bodies, including reused vectors,
// and diagnostics for malformed or duplicate files. It does not enforce the
// current data schema. It writes disposable cache files under .means/ and shares matching vectors
// through the common Git directory in supported worktrees.
func (c *Collection) Embed(ctx context.Context, opts EmbedOptions) (*ListResult, error) {
	c, err := c.operation(ctx)
	if err != nil {
		return nil, err
	}
	s, err := c.openEmbeddings()
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, fmt.Errorf("embeddings are not enabled; supply an EmbeddingConfig with WithEmbeddings")
	}
	defer s.close()
	// Embed is the only operation that replaces another profile's cache.
	s.foreign = false
	if opts.Force {
		s.rebuilding = s.shared != ""
		s.report("Clearing stored embeddings for forced refresh")
		s.records = map[string]embeddingRecord{}
		s.dirty = true
		if err := s.save(); err != nil {
			return nil, err
		}
	}
	return c.reconcileEmbeddings(s)
}

func (c *Collection) reconcileEmbeddings(s *embeddingStore) (*ListResult, error) {
	s.report("Scanning documents for embeddings")
	result, err := c.List(c.ctx, ListOptions{WithBody: true})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	before := s.generated
	s.report("Checking embeddings for %d documents", len(result.Documents))
	var pending []DocumentSummary
	for _, doc := range result.Documents {
		seen[doc.ID] = true
		if ok, err := s.reuse(doc.ID, contentHash(embeddingInput(doc.Frontmatter, *doc.Body)), true); err != nil {
			return nil, err
		} else if !ok {
			pending = append(pending, doc)
		}
	}
	removed := 0
	for id := range s.records {
		if !seen[id] {
			delete(s.records, id)
			removed++
			s.dirty = true
		}
	}
	for start := 0; start < len(pending); start += embeddingBatchSize {
		end := min(start+embeddingBatchSize, len(pending))
		batch := pending[start:end]
		inputs := make([]string, len(batch))
		for i, doc := range batch {
			inputs[i] = embeddingInput(doc.Frontmatter, *doc.Body)
		}
		s.report("Embedding documents %d–%d of %d using %s (%s)", start+1, end, len(pending), s.cfg.Model, s.cfg.Provider)
		vectors, err := s.embedBatch(inputs)
		if err != nil {
			return nil, fmt.Errorf("embed documents %d–%d of %d: %w", start+1, end, len(pending), err)
		}
		// Validate the whole response before changing records, then checkpoint
		// once per batch. A later failure preserves all completed batches.
		for i, doc := range batch {
			s.records[doc.ID] = embeddingRecord{doc.ID, contentHash(inputs[i]), vectors[i]}
			if err := s.publish(s.records[doc.ID]); err != nil {
				return nil, err
			}
		}
		s.dirty = true
		if err := s.save(); err != nil {
			return nil, err
		}
		s.generated += len(batch)
		s.report("Embedded %d/%d documents", end, len(pending))
	}
	if s.rebuilding {
		s.rebuilding = false
		s.dirty = true
	}
	if err := s.save(); err != nil {
		return nil, err
	}
	s.report("Embeddings ready: %d generated, %d reused, %d removed", s.generated-before, len(result.Documents)-(s.generated-before), removed)
	return result, nil
}

func (c *Collection) searchSemantic(opts SearchOptions) (*SearchResult, error) {
	s, err := c.embeddingStore()
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, fmt.Errorf("semantic search requires embeddings; supply an EmbeddingConfig with WithEmbeddings")
	}
	// Search never writes the cache, and writers replace it atomically, so read
	// a snapshot without waiting for the lock held by embed or mutations.
	if err := s.load(); err != nil {
		return nil, err
	}
	listed, err := c.List(c.ctx, ListOptions{WithBody: true})
	if err != nil {
		return nil, err
	}
	result := &SearchResult{Documents: []SearchHit{}, Diagnostics: listed.Diagnostics}
	var candidates []DocumentSummary
	for _, doc := range listed.Documents {
		if ok, err := s.reuse(doc.ID, contentHash(embeddingInput(doc.Frontmatter, *doc.Body)), false); err != nil {
			return nil, err
		} else if !ok {
			continue
		}
		if ok, err := opts.matches(doc.Frontmatter, *doc.Body); err != nil {
			return nil, err
		} else if ok {
			candidates = append(candidates, doc)
		}
	}
	if len(candidates) == 0 {
		return result, nil
	}
	query, err := s.embed(opts.Query)
	if err != nil {
		return nil, err
	}
	minScore := DefaultSemanticMinScore
	if opts.MinScore != nil {
		minScore = *opts.MinScore
	}
	for _, doc := range candidates {
		score := cosine(query, s.records[doc.ID].Vector)
		if score < minScore {
			continue
		}
		if opts.collect != nil {
			opts.collect(doc.Frontmatter)
			continue
		}
		hit := SearchHit{ID: doc.ID, Frontmatter: doc.Frontmatter, Score: &score}
		if opts.WithBody {
			hit.Body = doc.Body
		}
		result.Documents = append(result.Documents, hit)
	}
	sort.Slice(result.Documents, func(i, j int) bool {
		a, b := result.Documents[i], result.Documents[j]
		if *a.Score == *b.Score {
			return a.ID < b.ID
		}
		return *a.Score > *b.Score
	})
	opts.page(result, 0, true)
	return result, nil
}

func cosine(a, b []float32) float64 {
	var dot, aa, bb float64
	for i, x := range a {
		y := b[i]
		dot += float64(x) * float64(y)
		aa += float64(x) * float64(x)
		bb += float64(y) * float64(y)
	}
	return max(-1, min(1, dot/math.Sqrt(aa*bb)))
}
