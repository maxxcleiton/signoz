package logpipelinetypes

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/pipelinetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
	"github.com/swaggest/jsonschema-go"
	"github.com/vjeantet/grok"
)

const fieldPathExamples = `like attributes.name or attributes["name"]`

var (
	TimeLayoutTypeEpoch    = TimeLayoutType{valuer.NewString("epoch")}
	TimeLayoutTypeStrptime = TimeLayoutType{valuer.NewString("strptime")}
)

var (
	fieldPathRoots   = []string{"body", "attributes", "resource"}
	epochLayouts     = []string{"s", "ms", "us", "ns", "s.ms", "s.us", "s.ns"}
	severityLevels   = []string{"trace", "debug", "info", "warn", "error", "fatal"}
	jsonMappingKeys  = []string{"host", "service", "environment", "severity", "trace_id", "span_id", "trace_flags", "message"}
	errFieldRequired = errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "is required")
)

// FieldPath addresses a log field: body, attributes or resource, followed by
// .name or ["name"] accesses.
type FieldPath string

type Regex string

type GrokPattern string

type TimeLayout string

type TimeLayoutType struct {
	valuer.String
}

// SeverityMapping maps a severity level to the values that mean it.
type SeverityMapping map[string][]string

// JSONMapping maps a well-known field to the JSON keys it is read from, in priority order.
type JSONMapping map[string][]string

func (path FieldPath) Validate() error {
	if path == "" {
		return errFieldRequired
	}

	tree, err := parser.Parse(string(path))
	if err != nil {
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "must be a field, %s", fieldPathExamples)
	}

	root, ok := fieldPathRoot(tree.Node)
	if !ok {
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "must be a field, %s", fieldPathExamples)
	}
	if !slices.Contains(fieldPathRoots, root) {
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "must start with body, attributes or resource")
	}

	return nil
}

func (FieldPath) PrepareJSONSchema(schema *jsonschema.Schema) error {
	schema.WithFormat("log-field")
	return nil
}

func (regex Regex) Validate() error {
	if regex == "" {
		return errFieldRequired
	}

	if _, err := regexp.Compile(string(regex)); err != nil {
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "%s", err.Error())
	}

	return nil
}

func (regex Regex) NamedGroups() int {
	compiled, err := regexp.Compile(string(regex))
	if err != nil {
		return 0
	}

	count := 0
	for _, name := range compiled.SubexpNames() {
		if name != "" {
			count++
		}
	}

	return count
}

func (Regex) PrepareJSONSchema(schema *jsonschema.Schema) error {
	schema.WithFormat("regex")
	return nil
}

func (pattern GrokPattern) Validate() error {
	if pattern == "" {
		return errFieldRequired
	}

	// Same config as the collector's grok_parser.
	g, err := grok.NewWithConfig(&grok.Config{NamedCapturesOnly: true})
	if err != nil {
		return errors.WrapInternalf(err, ErrCodeLogPipelineInvalidInput, "failed to load grok patterns")
	}
	if _, err := g.Match(string(pattern), ""); err != nil {
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "%s", err.Error())
	}

	return nil
}

func (GrokPattern) PrepareJSONSchema(schema *jsonschema.Schema) error {
	schema.WithFormat("grok")
	return nil
}

func (TimeLayoutType) Enum() []any {
	return []any{
		TimeLayoutTypeEpoch,
		TimeLayoutTypeStrptime,
	}
}

func (layoutType TimeLayoutType) Validate() error {
	switch layoutType {
	case TimeLayoutTypeEpoch, TimeLayoutTypeStrptime:
		return nil
	default:
		return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "must be epoch or strptime")
	}
}

func (layout TimeLayout) Validate(layoutType TimeLayoutType) error {
	if layout == "" {
		return errFieldRequired
	}

	switch layoutType {
	case TimeLayoutTypeEpoch:
		if !slices.Contains(epochLayouts, string(layout)) {
			return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "must be one of %s", strings.Join(epochLayouts, ", "))
		}
	case TimeLayoutTypeStrptime:
		if _, err := pipelinetypes.RegexForStrptimeLayout(string(layout)); err != nil {
			return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "%s", err.Error())
		}
	}

	return nil
}

func (mapping SeverityMapping) Validate() error {
	for _, level := range slices.Sorted(maps.Keys(mapping)) {
		if !slices.Contains(severityLevels, level) {
			return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "%q is not a severity level; use one of %s", level, strings.Join(severityLevels, ", "))
		}
	}

	return nil
}

func (mapping JSONMapping) Validate() error {
	for _, key := range slices.Sorted(maps.Keys(mapping)) {
		if !slices.Contains(jsonMappingKeys, key) {
			return errors.NewInvalidInputf(ErrCodeLogPipelineInvalidInput, "%q is not a mapping key; use one of %s", key, strings.Join(jsonMappingKeys, ", "))
		}
	}

	return nil
}

func fieldPathRoot(node ast.Node) (string, bool) {
	switch node := node.(type) {
	case *ast.IdentifierNode:
		return node.Value, true
	case *ast.MemberNode:
		if _, ok := node.Property.(*ast.StringNode); !ok || node.Method {
			return "", false
		}
		return fieldPathRoot(node.Node)
	default:
		return "", false
	}
}

// fieldErrors collects spec problems; add ignores a nil err.
type fieldErrors []FieldError

func (errs *fieldErrors) add(path string, err error) {
	if err == nil {
		return
	}

	_, _, message, _, _, _ := errors.Unwrapb(err)
	*errs = append(*errs, FieldError{Path: path, Message: message})
}

func (errs *fieldErrors) addMessage(path string, message string) {
	*errs = append(*errs, FieldError{Path: path, Message: message})
}
