package formwerk

import "mime/multipart"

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

type Option struct {
	Value string
	Label string
}

func NewField(typ, name, label string) *Field {
	return &Field{
		Type:  typ,
		Name:  name,
		Label: label,
	}
}

func (f *Field) AddError(msg string) {
	f.Errors = append(f.Errors, msg)
}

func (f *Field) HasErrors() bool {
	return len(f.Errors) > 0
}

func (f Field) IsValid() bool {
	return f.Name != ""
}

var InvalidField Field
