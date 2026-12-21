package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeTraceParser = OperatorType{valuer.NewString("trace_parser")}
	traceParserDefinition   = newDefinition(OperatorTypeTraceParser, "Trace parser", "Sets the trace id, span id and trace flags of a log from its fields.", CategoryParse, func() TraceParserSpec {
		return TraceParserSpec{}
	})
)

type TraceParserSpec struct {
	TraceID    *TraceField `json:"traceId" description:"Where the trace id is read from."`
	SpanID     *TraceField `json:"spanId" description:"Where the span id is read from."`
	TraceFlags *TraceField `json:"traceFlags" description:"Where the trace flags are read from."`
}

type TraceField struct {
	ParseFrom FieldPath `json:"parseFrom" required:"true" description:"The field to read."`
}

func (spec TraceParserSpec) Validate() []FieldError {
	var errs fieldErrors
	if spec.TraceID == nil && spec.SpanID == nil && spec.TraceFlags == nil {
		errs.addMessage("", "needs at least one of traceId, spanId or traceFlags")
	}
	if spec.TraceID != nil {
		errs.add("traceId.parseFrom", spec.TraceID.ParseFrom.Validate())
	}
	if spec.SpanID != nil {
		errs.add("spanId.parseFrom", spec.SpanID.ParseFrom.Validate())
	}
	if spec.TraceFlags != nil {
		errs.add("traceFlags.parseFrom", spec.TraceFlags.ParseFrom.Validate())
	}

	return errs
}
