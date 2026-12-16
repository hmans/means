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
			if scan != nil && (object["anyOf"] != nil || object["oneOf"] != nil || object["if"] != nil) {
				scan.schemas = append(scan.schemas, ctx.Enqueue(nil))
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
	found   []reference
	schemas []*jsonschema.Schema
}

type refAlternatives struct {
	scan      *refScan
	branches  []*jsonschema.Schema
	exclusive bool
}

// anyOf must collect every match, even when the first branch succeeds.
// oneOf must discard all its links if a second branch also succeeds.
func (a *refAlternatives) Validate(ctx *jsonschema.ValidatorContext, v any) {
	start := len(a.scan.found)
	matched := -1
	for i, branch := range a.branches {
		before := len(a.scan.found)
		if ctx.Validate(branch, v, nil) != nil {
			a.scan.found = a.scan.found[:before]
			continue
		}
		if a.exclusive && matched != -1 {
			a.scan.found = a.scan.found[:start]
			ctx.AddError(&kind.OneOf{Subschemas: []int{matched, i}})
			return
		}
		matched = i
	}
	if matched == -1 {
		// A surrounding branch must see the failure too.
		if a.exclusive {
			ctx.AddError(&kind.OneOf{})
		} else {
			ctx.AddError(&kind.AnyOf{})
		}
	}
}

type refConditional struct {
	scan                              *refScan
	condition, thenBranch, elseBranch *jsonschema.Schema
}

func (c *refConditional) Validate(ctx *jsonschema.ValidatorContext, v any) {
	// The condition only selects a branch. Its references never count.
	start := len(c.scan.found)
	branch := c.thenBranch
	if ctx.Validate(c.condition, v, nil) != nil {
		branch = c.elseBranch
	}
	c.scan.found = c.scan.found[:start]
	if branch != nil {
		if err := ctx.Validate(branch, v, nil); err != nil {
			c.scan.found = c.scan.found[:start]
			ctx.AddErr(err)
		}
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
	for _, schema := range scan.schemas {
		if len(schema.AnyOf) > 0 {
			schema.Extensions = append(schema.Extensions, &refAlternatives{scan: &scan, branches: schema.AnyOf})
			schema.AnyOf = nil
		}
		if len(schema.OneOf) > 0 {
			schema.Extensions = append(schema.Extensions, &refAlternatives{scan: &scan, branches: schema.OneOf, exclusive: true})
			schema.OneOf = nil
		}
		if schema.If != nil {
			schema.Extensions = append(schema.Extensions, &refConditional{
				scan: &scan, condition: schema.If, thenBranch: schema.Then, elseBranch: schema.Else,
			})
			schema.If, schema.Then, schema.Else = nil, nil, nil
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
