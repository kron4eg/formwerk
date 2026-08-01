package formwerk

import (
	"net/url"
	"reflect"
)

type FieldSet[T any] struct {
	Form      T
	fields    map[string]Field
	order     []string
	submitted bool
	encoding  string
	errors    []string
}

func NewFieldSet[T any]() *FieldSet[T] {
	return &FieldSet[T]{
		fields: make(map[string]Field),
	}
}

func (fs *FieldSet[T]) Add(f Field) {
	fs.order = append(fs.order, f.Name)
	fs.fields[f.Name] = f
	if f.Type == "file" {
		fs.encoding = "multipart/form-data"
	}
}

func (fs *FieldSet[T]) Field(name string) (Field, bool) {
	f, ok := fs.fields[name]
	return f, ok
}

func (fs *FieldSet[T]) AddFieldError(name string, err string) {
	f := fs.fields[name]
	f.Errors = append(f.Errors, err)
	fs.fields[name] = f
}

func (fs *FieldSet[T]) Fields() []Field {
	result := make([]Field, 0, len(fs.order))
	for _, name := range fs.order {
		result = append(result, fs.fields[name])
	}
	return result
}

func (fs *FieldSet[T]) SetData(values url.Values) error {
	fs.errors = nil
	for name := range fs.fields {
		f := fs.fields[name]
		f.Errors = nil
		fs.fields[name] = f
	}

	decoded, err := Decode[T](values)
	if err != nil {
		return err
	}
	fs.Form = decoded

	for _, f := range fs.fields {
		f.Value = values.Get(f.Name)
		f.Values = values[f.Name]
		fs.fields[f.Name] = f
	}

	fs.submitted = true

	errs := Validate(fs.Form)
	MapValidationErrors(fs, fs.Form, errs)
	return errs
}

func (fs *FieldSet[T]) Valid() bool {
	if !fs.submitted {
		return false
	}

	if len(fs.errors) > 0 {
		return false
	}

	for _, f := range fs.fields {
		if f.HasErrors() {
			return false
		}
	}

	return true
}

func (fs *FieldSet[T]) Submitted() bool {
	return fs.submitted
}

func (fs *FieldSet[T]) AddFormError(msg string) {
	fs.errors = append(fs.errors, msg)
}

func (fs *FieldSet[T]) Errors() []string {
	return fs.errors
}

func (fs *FieldSet[T]) Encoding() string {
	return fs.encoding
}

func (fs *FieldSet[T]) HasErrors() bool {
	if !fs.submitted {
		return false
	}
	return !fs.Valid()
}

// FieldSetFrom can take nil as values to construct empty FieldSet.
func FieldSetFrom[T any](values url.Values) (*FieldSet[T], error) {
	var t T
	fs := NewFieldSet[T]()

	rt := reflectStructType(t)
	if rt == nil {
		return fs, nil
	}

	for f := range rt.Fields() {
		formTag := f.Tag.Get("form")
		if formTag == "" || formTag == "-" {
			continue
		}

		fieldState := buildFieldState(f, formTag)
		fs.Add(*fieldState)
	}

	if len(values) > 0 {
		if err := fs.SetData(values); err != nil {
			return fs, err
		}
	}

	return fs, nil
}

func reflectStructType(t any) reflect.Type {
	rt := reflect.TypeOf(t)
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct {
		return nil
	}
	return rt
}

func buildFieldState(f reflect.StructField, formTag string) *Field {
	fs := &Field{
		Name:  formTag,
		Type:  "text",
		Label: formTag,
	}

	applyFieldTag(fs, f.Tag.Get("field"))
	validateTag := f.Tag.Get("validate")
	fs.Required = tagHasKeyword(validateTag, "required")

	return fs
}
