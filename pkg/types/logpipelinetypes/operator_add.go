package logpipelinetypes

import (
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/expr-lang/expr/parser"
)

var (
	OperatorTypeAdd = OperatorType{valuer.NewString("add")}
	addDefinition   = newDefinition(OperatorTypeAdd, "Add", "Sets a field to a value or to the result of an expression.", CategoryTransform, func() AddSpec {
		return AddSpec{}
	})
)

type AddSpec struct {
	Field FieldPath `json:"field" required:"true" description:"The field to set."`
	Value string    `json:"value" description:"The value to set. Exactly one of value and expr is set."`
	Expr  string    `json:"expr" description:"An expression whose result is set, like attributes.bytes * 8. Exactly one of value and expr is set."`
}

func (spec AddSpec) Validate() []FieldError {
	var errs fieldErrors
	errs.add("field", spec.Field.Validate())
	if (spec.Value == "") == (spec.Expr == "") {
		errs.addMessage("", "needs exactly one of value or expr")
	}
	if spec.Expr != "" {
		if _, err := parser.Parse(spec.Expr); err != nil {
			errs.addMessage("expr", "is not a valid expression: "+err.Error())
		}
	}

	return errs
}
