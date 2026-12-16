package collection

import (
	"context"
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
)

// Diagnostic identifies one problem with a stored document. Path is relative
// to the collection so files without a readable ID can still be located.
type Diagnostic struct {
	// ID is empty when the file has no readable document ID. Cache warnings may
	// identify an orphaned vector whose document no longer exists.
	ID string `json:"id"`
	// Path is relative to the collection directory, including cache paths.
	Path string `json:"path"`
	// Error is a human-readable explanation, not a stable programmatic code.
	Error string `json:"error"`
}

// DoctorResult reports document health independently of embedding cache warnings.
// A completed check can return a nil error while Healthy is false.
type DoctorResult struct {
	// Healthy is true when no document diagnostics were found. Warnings do not
	// affect it; fatal filesystem or cache-read failures return an error instead.
	Healthy bool `json:"healthy"`
	// Checked counts visible document files, including malformed files and
	// duplicate occurrences. Hidden paths, symlinks, and nested collections are
	// excluded, as is MEANS.md.
	Checked int `json:"checked"`
	// Diagnostics reports malformed envelopes, duplicate IDs, data that does
	// not satisfy the loaded schema, and RefKeyword values naming missing documents.
	Diagnostics []Diagnostic `json:"diagnostics"`
	// Warnings reports missing, stale, orphaned, corrupt, or incompatible
	// embedding caches when embeddings are enabled. Doctor does not repair them
	// or call the embedding provider; use Embed to refresh vectors.
	Warnings []Diagnostic `json:"warnings,omitempty"`
}

// Doctor inspects every visible document against the loaded schema without
// changing any files. Malformed envelopes, duplicate IDs, and references to
// documents missing from this collection are also reported.
func (c *Collection) Doctor(ctx context.Context) (*DoctorResult, error) {
	c, err := c.operation(ctx)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(c.path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	entries, err := scanDocuments(root)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, entry := range entries {
		if entry.doc != nil && entry.doc.ID != "" {
			counts[entry.doc.ID]++
		}
	}
	result := &DoctorResult{Healthy: true, Checked: len(entries), Diagnostics: []Diagnostic{}}
	// Read the atomically replaced cache without locking or creating files.
	embeddings, err := c.embeddingStore()
	if err != nil {
		return nil, err
	}
	if embeddings != nil {
		if err := embeddings.load(); err != nil {
			return nil, err
		}
		if embeddings.dirty {
			result.Warnings = append(result.Warnings, Diagnostic{Path: ".means/embeddings.jsonl", Error: "embedding cache is corrupt or incompatible with the current configuration; refresh embeddings"})
		}
	}
	references, err := c.references()
	if err != nil {
		return nil, err
	}
	eligible := map[string]bool{}
	for _, entry := range entries {
		id := ""
		if entry.doc != nil {
			id = entry.doc.ID
		}
		add := func(err error) {
			result.Diagnostics = append(result.Diagnostics, Diagnostic{ID: id, Path: path.Clean(entry.filename), Error: err.Error()})
			result.Healthy = false
		}
		if entry.err != nil {
			add(entry.err)
		}
		if id != "" && counts[id] > 1 {
			add(fmt.Errorf("%w %q; resolve the duplicate files", ErrDuplicateID, id))
		}
		if entry.err == nil {
			data := entry.doc.Frontmatter["data"].(map[string]any)
			if err := c.validateData(data); err != nil {
				add(err)
			}
			if references != nil {
				for _, ref := range references(data) {
					if counts[ref.id] == 0 {
						add(fmt.Errorf("reference at '%s' points to missing document %q", ref.field, ref.id))
					}
				}
			}
			if embeddings != nil && counts[id] == 1 {
				eligible[id] = true
				previousWarning := embeddings.sharedWarning
				usable := embeddings.reuse(id, contentHash(embeddingInput(entry.doc.Frontmatter, entry.doc.Body)), false)
				if usable {
					continue
				}
				_, exists := embeddings.records[id]
				warn := func(message string) {
					result.Warnings = append(result.Warnings, Diagnostic{ID: id, Path: path.Clean(entry.filename), Error: message})
				}
				if previousWarning != embeddings.sharedWarning {
					warn(embeddings.sharedWarning)
				}
				if !exists {
					warn("document has no usable embedding; refresh embeddings")
				} else {
					warn("document embedding is stale; refresh embeddings")
				}
			}
		}
	}
	if embeddings != nil {
		var orphaned []string
		for id := range embeddings.records {
			if !eligible[id] {
				orphaned = append(orphaned, id)
			}
		}
		sort.Strings(orphaned)
		for _, id := range orphaned {
			result.Warnings = append(result.Warnings, Diagnostic{ID: id, Path: ".means/embeddings.jsonl", Error: "orphaned embedding has no unique valid document in this collection; refresh embeddings"})
		}
	}
	return result, nil
}

// pointer formats a JSON Pointer relative to frontmatter.data.
func pointer(location []string) string {
	escaped := make([]string, len(location))
	for i, token := range location {
		escaped[i] = strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
	}
	return strings.Join(escaped, "/")
}
