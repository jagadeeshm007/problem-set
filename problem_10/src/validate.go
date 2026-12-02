// Package validate checks struct fields against `validate:"..."` tags using reflection.
package validate

import "errors"

var (
	// ErrNotStruct is returned when Struct gets something other than a struct or non-nil pointer to one.
	ErrNotStruct = errors.New("validate: expected a struct or pointer to struct")
	// ErrBadTag is wrapped when a tag is malformed: unknown rule, bad argument,
	// or a rule that can't apply to the field's kind (e.g. min on a bool).
	ErrBadTag = errors.New("validate: bad tag")
)

// FieldError describes one field that failed one rule.
type FieldError struct {
	Field string // dotted path: "Address.City", "Items[2].SKU"
	Rule  string // rule name without its argument: "min", "required", ...
}

// Error returns e.g. "Address.City: failed required".
func (e FieldError) Error() string {
	// TODO: implement
	return ""
}

// Errors is every FieldError found, in field declaration order.
type Errors []FieldError

// Error joins all field errors with "; ".
func (e Errors) Error() string {
	// TODO: implement
	return ""
}

// Struct validates v. It returns nil if v is valid, Errors if fields failed,
// or an error wrapping ErrNotStruct / ErrBadTag. See question.md for the rules.
func Struct(v any) error {
	// TODO: implement
	return nil
}
