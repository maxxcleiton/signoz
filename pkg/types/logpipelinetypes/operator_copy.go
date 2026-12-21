package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeCopy = OperatorType{valuer.NewString("copy")}
	copyDefinition   = newDefinition(OperatorTypeCopy, "Copy", "Copies a field to another field, replacing its value.", CategoryTransform, func() CopySpec {
		return CopySpec{}
	})
)

type CopySpec struct {
	From FieldPath `json:"from" required:"true" description:"The field to copy."`
	To   FieldPath `json:"to" required:"true" description:"The field to copy it to."`
}

func (spec CopySpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("from", spec.From.Validate())
	errs.add("to", spec.To.Validate())

	return errs
}
