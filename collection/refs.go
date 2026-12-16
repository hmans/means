package collection

import (
	"cmp"
	"context"
	"os"
	"slices"
	"strings"
)

// Reference describes one schema-marked link relative to the requested document.
type Reference struct {
	// Field is a JSON Pointer relative to the source document's data.
	Field string `json:"field"`
	// ID identifies the target for outgoing links or the source for incoming links.
	ID string `json:"id"`
	// Title is the other document's title, omitted when it cannot be resolved.
	Title string `json:"title,omitempty"`
	// Unresolved means no unique readable target exists in this collection.
	Unresolved bool `json:"unresolved,omitempty"`
}

// RefsResult lists direct links in both directions for one document.
type RefsResult struct {
	// ID is the requested document's stored ID.
	ID string `json:"id"`
	// Outgoing contains references in this document, including unresolved targets.
	Outgoing []Reference `json:"outgoing"`
	// Incoming contains references to this document from readable, unique sources.
	Incoming []Reference `json:"incoming"`
	// Diagnostics lists malformed files and duplicate IDs excluded from the scan.
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// Refs finds direct references marked by RefKeyword in one offline collection
// scan. The requested document must be readable by the same rules as Read.
// Each field occurrence appears once per direction, ordered by field then ID.
// Array indices sort numerically, including those in nested paths.
// Self-references appear in both directions. Markdown bodies are ignored.
func (c *Collection) Refs(ctx context.Context, id string) (*RefsResult, error) {
	c, err := c.operation(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateDocumentID(id); err != nil {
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
	if _, err := findDocument(entries, id); err != nil {
		return nil, err
	}
	docs, diagnostics := validDocuments(entries)
	result := &RefsResult{ID: id, Outgoing: []Reference{}, Incoming: []Reference{}, Diagnostics: diagnostics}
	references, err := c.references()
	if err != nil {
		return nil, err
	}
	if references == nil {
		return result, nil
	}
	titles := make(map[string]string, len(docs))
	for _, doc := range docs {
		titles[doc.ID] = doc.Frontmatter["title"].(string)
	}
	for _, doc := range docs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for _, ref := range references(doc.Frontmatter["data"].(map[string]any)) {
			if doc.ID != id && ref.id != id {
				continue
			}
			field := "/" + pointer(ref.location)
			if doc.ID == id {
				title, ok := titles[ref.id]
				result.Outgoing = append(result.Outgoing, Reference{Field: field, ID: ref.id, Title: title, Unresolved: !ok})
			}
			if ref.id == id {
				result.Incoming = append(result.Incoming, Reference{Field: field, ID: doc.ID, Title: titles[doc.ID]})
			}
		}
	}
	result.Outgoing = orderedReferences(result.Outgoing)
	result.Incoming = orderedReferences(result.Incoming)
	return result, nil
}

// Several schema branches can visit the same field during validation.
func orderedReferences(refs []Reference) []Reference {
	slices.SortFunc(refs, func(a, b Reference) int {
		if a.Field != b.Field {
			return compareRefFields(a.Field, b.Field)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return slices.Compact(refs)
}

// Compare JSON Pointer segments. Index-shaped keys form a separate group
// so comparisons stay transitive even when object keys mix digits and text.
func compareRefFields(a, b string) int {
	isIndex := func(s string) bool {
		return s != "" && (s == "0" || s[0] != '0') && strings.Trim(s, "0123456789") == ""
	}
	for {
		x, restA, moreA := strings.Cut(a, "/")
		y, restB, moreB := strings.Cut(b, "/")
		if x == y && moreA && moreB {
			a, b = restA, restB
			continue
		}
		if x == y {
			return strings.Compare(a, b)
		}
		ix, iy := isIndex(x), isIndex(y)
		switch {
		case ix && !iy:
			return -1
		case !ix && iy:
			return 1
		case ix && len(x) != len(y):
			return cmp.Compare(len(x), len(y))
		default:
			return strings.Compare(x, y)
		}
	}
}
