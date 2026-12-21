package logpipelinetypes

import "github.com/SigNoz/signoz/pkg/valuer"

var (
	OperatorTypeMove = OperatorType{valuer.NewString("move")}
	moveDefinition   = newDefinition(OperatorTypeMove, "Move", "Moves a field to another field, replacing its value.", CategoryTransform, func() MoveSpec {
		return MoveSpec{}
	})
)

type MoveSpec struct {
	From FieldPath `json:"from" required:"true" description:"The field to move."`
	To   FieldPath `json:"to" required:"true" description:"The field to move it to."`
}

func (spec MoveSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("from", spec.From.Validate())
	errs.add("to", spec.To.Validate())

	return errs
}
