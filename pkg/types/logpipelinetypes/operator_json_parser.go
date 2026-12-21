package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeJSONParser = OperatorType{valuer.NewString("json_parser")}
	jsonParserDefinition   = newDefinition(OperatorTypeJSONParser, "JSON parser", "Parses a JSON string field into fields.", CategoryParse, func() JSONParserSpec {
		return JSONParserSpec{ParseFrom: "body", ParseTo: "attributes"}
	})
)

type JSONParserSpec struct {
	ParseFrom        FieldPath   `json:"parseFrom" description:"The field to parse. Defaults to body."`
	ParseTo          FieldPath   `json:"parseTo" description:"The field the parsed keys are written under. Defaults to attributes."`
	EnableFlattening bool        `json:"enableFlattening" description:"Flattens nested objects into dotted keys."`
	EnablePaths      bool        `json:"enablePaths" description:"With flattening, names each key by its full path."`
	PathPrefix       string      `json:"pathPrefix" description:"With flattening and paths, a prefix for every key."`
	Mapping          JSONMapping `json:"mapping" description:"Well-known fields (host, service, environment, severity, trace_id, span_id, trace_flags, message) and the JSON keys they are read from, in priority order."`
}

func (spec JSONParserSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("parseFrom", spec.ParseFrom.Validate())
	errs.add("parseTo", spec.ParseTo.Validate())
	errs.add("mapping", spec.Mapping.Validate())

	return errs
}
