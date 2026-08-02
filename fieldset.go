package formwerk

import (
	"errors"
	"mime/multipart"
	"net/url"
	"reflect"
	"slices"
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
	if !slices.Contains(fs.order, f.Name) {
		fs.order = append(fs.order, f.Name)
	}

	fs.fields[f.Name] = f
	if f.Type == "file" {
		fs.encoding = "multipart/form-data"
	}
}

func (fs *FieldSet[T]) Field(name string) Field {
	f, ok := fs.fields[name]
	if !ok {
		return InvalidField
	}
	return f
}

func (fs *FieldSet[T]) FieldFor(fieldPtr any) Field {
	ptrVal := reflect.ValueOf(fieldPtr)
	if ptrVal.Kind() != reflect.Pointer || ptrVal.IsNil() {
		return InvalidField
	}

	formPtr := reflect.ValueOf(&fs.Form).Pointer()
	fieldAddr := ptrVal.Pointer()
	if fieldAddr < formPtr {
		return InvalidField
	}

	offset := fieldAddr - formPtr
	tt := reflect.TypeFor[T]()

	for f := range tt.Fields() {
		if f.Offset == offset {
			formTag := f.Tag.Get("form")
			if formTag == "" || formTag == "-" {
				return InvalidField
			}
			field, _ := fs.fields[formTag]
			return field
		}
	}
	return InvalidField
}

func (fs *FieldSet[T]) AddFieldError(name string, err string) {
	f, ok := fs.fields[name]
	if !ok {
		return
	}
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
	decoded, err := Decode[T](values)
	if err != nil {
		return err
	}

	fs.errors = nil
	for name := range fs.fields {
		f := fs.fields[name]
		f.Errors = nil
		f.FileHeaders = nil
		fs.fields[name] = f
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

func (fs *FieldSet[T]) SetMultipartData(form *multipart.Form) error {
	decoded, err := Decode[T](url.Values(form.Value))
	if err != nil {
		return err
	}

	fs.errors = nil
	for name := range fs.fields {
		f := fs.fields[name]
		f.Errors = nil
		f.FileHeaders = nil
		fs.fields[name] = f
	}

	for _, f := range fs.fields {
		f.Value = url.Values(form.Value).Get(f.Name)
		f.Values = form.Value[f.Name]

		if f.Type == "file" {
			f.FileHeaders = form.File[f.Name]
		}
		fs.fields[f.Name] = f
	}

	fs.populateFileNames(&decoded)
	fs.Form = decoded
	fs.submitted = true

	errs := Validate(fs.Form)
	MapValidationErrors(fs, fs.Form, errs)
	return errs
}

func (fs *FieldSet[T]) populateFileNames(val *T) {
	rt := reflect.TypeOf(val).Elem()
	rv := reflect.ValueOf(val).Elem()

	for i := range rt.NumField() {
		sf := rt.Field(i)
		formTag := sf.Tag.Get("form")
		if formTag == "" || formTag == "-" {
			continue
		}

		field, ok := fs.fields[formTag]
		if !ok || field.Type != "file" {
			continue
		}

		fv := rv.Field(i)
		if !fv.CanSet() {
			continue
		}

		setFieldFileNames(fv, field)
	}
}

func setFieldFileNames(fv reflect.Value, field Field) {
	switch fv.Kind() {
	case reflect.String:
		if len(field.FileHeaders) > 0 {
			fv.SetString(field.FileHeaders[0].Filename)
		}
	case reflect.Slice:
		if fv.Type().Elem().Kind() == reflect.String {
			names := make([]string, len(field.FileHeaders))
			for j, fh := range field.FileHeaders {
				names[j] = fh.Filename
			}
			fv.Set(reflect.ValueOf(names))
		}
	}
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

// errPointerType is returned by FieldSetFrom when T is a pointer type.
var errPointerType = errors.New("form type cannot be a pointer")

// FieldSetFrom can take nil as values to construct empty FieldSet.
func FieldSetFrom[T any](values url.Values) (*FieldSet[T], error) {
	var t T
	fs := NewFieldSet[T]()

	rt := reflect.TypeOf(t)
	if rt != nil && rt.Kind() == reflect.Pointer {
		return fs, errPointerType
	}

	rt = reflectStructType(t)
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
	if rt == nil || rt.Kind() != reflect.Struct {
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
