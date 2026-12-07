package schema

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/google/jsonschema-go/jsonschema"
)

// OutputValidator enforces the original tool contract locally, independently of
// how a particular provider advertises, lowers, or enforces its schema.
type OutputValidator struct{ resolved *jsonschema.Resolved }

// NewOutputValidator compiles once. A nil loader disallows external references;
// neither configuring nor invoking an output tool should cause external I/O.
func NewOutputValidator(spec map[string]any) *OutputValidator {
	raw, err := json.Marshal(spec)
	if err != nil {
		return nil
	}
	var declared jsonschema.Schema
	if json.Unmarshal(raw, &declared) != nil {
		return nil
	}
	resolved, err := declared.Resolve(nil)
	if err != nil {
		return nil
	}
	return &OutputValidator{resolved}
}

// CheckObject preserves the submitted JSON on success (without whitespace).
// Validator errors can include submitted fields or values: never echo them.
func (v *OutputValidator) CheckObject(args json.RawMessage) (string, error) {
	if v == nil || v.resolved == nil {
		return "", errors.New("invalid structured output tool schema")
	}
	var object map[string]any
	if json.Unmarshal(args, &object) != nil || object == nil {
		return "", errors.New("structured output must be a JSON object")
	}
	if v.resolved.Validate(object) != nil {
		return "", errors.New("output does not match the declared schema; correct the arguments and resubmit without repeating the task")
	}
	var b bytes.Buffer
	if err := json.Compact(&b, args); err != nil {
		return "", errors.New("cannot compact structured output")
	}
	return b.String(), nil
}
