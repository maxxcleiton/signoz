package logpipelinetypes

import (
	"fmt"

	"github.com/SigNoz/signoz/pkg/valuer"
)

var (
	OperatorTypeRetain = OperatorType{valuer.NewString("retain")}
	retainDefinition   = newDefinition(OperatorTypeRetain, "Retain", "Keeps only the listed attributes and resource fields and removes the rest.", CategoryTransform, func() RetainSpec {
		return RetainSpec{}
	})
)

type RetainSpec struct {
	Fields []FieldPath `json:"fields" required:"true" nullable:"false" description:"The fields to keep."`
}

func (spec RetainSpec) Validate() []FieldError {
	var errs fieldErrors
	if len(spec.Fields) == 0 {
		errs.add("fields", errFieldRequired)
	}
	for idx, field := range spec.Fields {
		errs.add(fmt.Sprintf("fields[%d]", idx), field.Validate())
	}

	return errs
}
