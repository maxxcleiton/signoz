package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeGrokParser = OperatorType{valuer.NewString("grok_parser")}
	grokParserDefinition   = newDefinition(OperatorTypeGrokParser, "Grok parser", "Parses a field with a grok pattern into named fields.", CategoryParse, func() GrokParserSpec {
		return GrokParserSpec{ParseFrom: "body", ParseTo: "attributes"}
	})
)

type GrokParserSpec struct {
	Pattern   GrokPattern `json:"pattern" required:"true" description:"The grok pattern. Each named capture becomes a field."`
	ParseFrom FieldPath   `json:"parseFrom" description:"The field to parse. Defaults to body."`
	ParseTo   FieldPath   `json:"parseTo" description:"The field the captures are written under. Defaults to attributes."`
}

func (spec GrokParserSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("pattern", spec.Pattern.Validate())
	errs.add("parseFrom", spec.ParseFrom.Validate())
	errs.add("parseTo", spec.ParseTo.Validate())

	return errs
}
