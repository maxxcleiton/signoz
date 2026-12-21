package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeSeverityParser = OperatorType{valuer.NewString("severity_parser")}
	severityParserDefinition   = newDefinition(OperatorTypeSeverityParser, "Severity parser", "Sets the severity of a log from one of its fields.", CategoryParse, func() SeverityParserSpec {
		return SeverityParserSpec{}
	})
)

type SeverityParserSpec struct {
	ParseFrom     FieldPath       `json:"parseFrom" required:"true" description:"The field to read the severity from."`
	Mapping       SeverityMapping `json:"mapping" description:"Severity levels (trace, debug, info, warn, error, fatal) and the values that mean them."`
	OverwriteText bool            `json:"overwriteText" description:"Replaces severity_text with the mapped level."`
}

func (spec SeverityParserSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("parseFrom", spec.ParseFrom.Validate())
	errs.add("mapping", spec.Mapping.Validate())

	return errs
}
