package collection

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/message"
)

// RefKeyword marks schema locations whose values are IDs of documents in the
// same collection. Writes check the ID syntax; Doctor reports missing targets.
const RefKeyword = "x-means-ref"

// reference is one document ID found at a data location marked by RefKeyword.
type reference struct {
	field string
	id    string
}

type refExt struct {
	scan *refScan
}

func (r *refExt) Validate(ctx *jsonschema.ValidatorContext, v any) {
	id, ok := v.(string)
	if !ok || validateDocumentID(id) != nil {
		ctx.AddError(&invalidRef{})
		return
	}
	if r.scan != nil {
		r.scan.found = append(r.scan.found, reference{field: "/" + pointer(ctx.ValueLocation()), id: id})
	}
}

type invalidRef struct{}

func (*invalidRef) KeywordPath() []string { return []string{RefKeyword} }

func (*invalidRef) LocalizedString(*message.Printer) string {
	return "must be a document ID string"
}

// refVocabulary registers RefKeyword. Only the private scan validator collects links.
func refVocabulary(scan *refScan, uses *bool) (*jsonschema.Vocabulary, error) {
	url := "https://github.com/hmans/means/vocab/ref"
	meta, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"properties":{"` + RefKeyword + `":{"type":"boolean"}}}`))
	if err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(url, meta); err != nil {
		return nil, err
	}
	schema, err := compiler.Compile(url)
	if err != nil {
		return nil, err
	}
	return &jsonschema.Vocabulary{
		URL:    url,
		Schema: schema,
		Compile: func(ctx *jsonschema.CompilerContext, object map[string]any) (jsonschema.SchemaExt, error) {
			if scan != nil && object["anyOf"] != nil {
				scan.alternatives = append(scan.alternatives, ctx.Enqueue(nil))
			}
			if enabled, _ := object[RefKeyword].(bool); !enabled {
				return nil, nil
			}
			*uses = true
			return &refExt{scan: scan}, nil
		},
	}, nil
}

// compileSchema compiles a self-contained schema document with the means
// vocabulary. scan may be nil when references need not be collected.
func compileSchema(location string, doc any, scan *refScan) (*jsonschema.Schema, bool, error) {
	var uses bool
	vocabulary, err := refVocabulary(scan, &uses)
	if err != nil {
		return nil, false, err
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(selfContainedLoader{})
	compiler.RegisterVocabulary(vocabulary)
	compiler.AssertVocabs()
	if err := compiler.AddResource(location, doc); err != nil {
		return nil, false, fmt.Errorf("register JSON Schema: %w", err)
	}
	validator, err := compiler.Compile(location)
	if err != nil {
		return nil, false, fmt.Errorf("invalid JSON Schema: %w", err)
	}
	return validator, uses, nil
}

type refScan struct {
	found        []reference
	alternatives []*jsonschema.Schema
}

type refAnyOf struct {
	scan     *refScan
	branches []*jsonschema.Schema
}

// The default anyOf validator can stop at the first match. For reference
// discovery we need every match, and must discard links from failed branches.
func (a *refAnyOf) Validate(ctx *jsonschema.ValidatorContext, v any) {
	matched := false
	for _, branch := range a.branches {
		start := len(a.scan.found)
		if ctx.Validate(branch, v, nil) != nil {
			a.scan.found = a.scan.found[:start]
		} else {
			matched = true
		}
	}
	if !matched {
		// A surrounding branch must see the failure too.
		ctx.AddError(&kind.AnyOf{})
	}
}

// references returns a function listing the reference values in data, or nil
// when the loaded schema does not use RefKeyword. The function is not safe for
// concurrent use.
func (c *Collection) references() (func(map[string]any) []reference, error) {
	if !c.usesRefs {
		return nil, nil
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(c.schema))
	if err != nil {
		return nil, err
	}
	var scan refScan
	validator, _, err := compileSchema(filepath.Join(c.path, ConfigFilename), doc, &scan)
	if err != nil {
		return nil, err
	}
	// Keep the normal validator and its detailed validation errors unchanged.
	for _, schema := range scan.alternatives {
		if len(schema.AnyOf) > 0 {
			schema.Extensions = append(schema.Extensions, &refAnyOf{scan: &scan, branches: schema.AnyOf})
			schema.AnyOf = nil
		}
	}
	return func(data map[string]any) []reference {
		scan.found = nil
		_ = validator.Validate(data)
		// A field can be marked by more than one successful branch.
		seen := make(map[reference]bool)
		return slices.DeleteFunc(scan.found, func(ref reference) bool {
			duplicate := seen[ref]
			seen[ref] = true
			return duplicate
		})
	}, nil
}
