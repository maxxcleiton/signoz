package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeTimeParser = OperatorType{valuer.NewString("time_parser")}
	timeParserDefinition   = newDefinition(OperatorTypeTimeParser, "Timestamp parser", "Sets the timestamp of a log from one of its fields.", CategoryParse, func() TimeParserSpec {
		return TimeParserSpec{}
	})
)

type TimeParserSpec struct {
	ParseFrom  FieldPath      `json:"parseFrom" required:"true" description:"The field to read the timestamp from."`
	LayoutType TimeLayoutType `json:"layoutType" required:"true" description:"How layout is read."`
	Layout     TimeLayout     `json:"layout" required:"true" description:"For epoch, the unit: s, ms, us, ns, s.ms, s.us or s.ns. For strptime, a format like %Y-%m-%dT%H:%M:%S%z."`
}

func (spec TimeParserSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("parseFrom", spec.ParseFrom.Validate())
	if err := spec.LayoutType.Validate(); err != nil {
		errs.add("layoutType", err)
	} else {
		errs.add("layout", spec.Layout.Validate(spec.LayoutType))
	}

	return errs
}
