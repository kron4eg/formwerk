package formwerk

import "mime/multipart"

// Field represents a single form field with its properties, current values,
// validation errors, and optional file upload attachments.
type Field struct {
	Name  string
	Type  string
	Label string

	Value  string
	Values []string
	Errors []string

	FileHeaders []*multipart.FileHeader

	Placeholder  string
	HelpText     string
	Autocomplete string
	Options      []Option
	Rows         int
	Multiple     bool
	Accept       string
	Min          string
	Max          string
	Step         string
	Pattern      string
	Attrs        map[string]any
	Required     bool
}

// Option represents a single option in a select/datalist field.
type Option struct {
	Value string
	Label string
}

// NewField creates a new Field with the given type, name, and label.
func NewField(typ, name, label string) *Field {
	return &Field{
		Type:  typ,
		Name:  name,
		Label: label,
	}
}

// AddError appends a validation error message to the field.
func (f *Field) AddError(msg string) {
	f.Errors = append(f.Errors, msg)
}

// HasErrors reports whether the field has any validation errors.
func (f *Field) HasErrors() bool {
	return len(f.Errors) > 0
}

// IsValid reports whether the Field is a real, initialized field
// (as opposed to the InvalidField sentinel).
func (f Field) IsValid() bool {
	return f.Name != ""
}

// InvalidField is a sentinel value returned by Field and FieldFor when
// the requested field cannot be found. Check IsValid before using.
var InvalidField Field
