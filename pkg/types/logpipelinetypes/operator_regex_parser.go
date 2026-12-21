package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeRegexParser = OperatorType{valuer.NewString("regex_parser")}
	regexParserDefinition   = newDefinition(OperatorTypeRegexParser, "Regex parser", "Parses a field with a regular expression into its named capture groups.", CategoryParse, func() RegexParserSpec {
		return RegexParserSpec{ParseFrom: "body", ParseTo: "attributes"}
	})
)

type RegexParserSpec struct {
	Regex     Regex     `json:"regex" required:"true" description:"The regular expression, in Go syntax. Each named capture group becomes a field."`
	ParseFrom FieldPath `json:"parseFrom" description:"The field to parse. Defaults to body."`
	ParseTo   FieldPath `json:"parseTo" description:"The field the captures are written under. Defaults to attributes."`
}

func (spec RegexParserSpec) Validate() []FieldError {
	var errs fieldErrors
	if err := spec.Regex.Validate(); err != nil {
		errs.add("regex", err)
	} else if spec.Regex.NamedGroups() == 0 {
		errs.addMessage("regex", "must have at least one named capture group, like (?P<name>...)")
	}
	errs.add("parseFrom", spec.ParseFrom.Validate())
	errs.add("parseTo", spec.ParseTo.Validate())

	return errs
}
