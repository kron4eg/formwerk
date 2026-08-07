package formwerk

import (
	"errors"
	"mime/multipart"
	"net/url"
	"reflect"
	"slices"
)

// FieldSet is a generic form container that holds field definitions,
// the decoded form struct, submission state, and form-level errors.
type FieldSet[T any] struct {
	Form      T
	fields    map[string]Field
	order     []string
	submitted bool
	encoding  string
	errors    []string
}

// NewFieldSet creates an empty FieldSet for the given type parameter.
func NewFieldSet[T any]() *FieldSet[T] {
	return &FieldSet[T]{
		fields: make(map[string]Field),
	}
}

// Add registers a field in the FieldSet. If the field type is "file",
// the encoding is automatically set to multipart/form-data.
func (fs *FieldSet[T]) Add(f Field) {
	if !slices.Contains(fs.order, f.Name) {
		fs.order = append(fs.order, f.Name)
	}

	fs.fields[f.Name] = f
	if f.Type == "file" {
		fs.encoding = "multipart/form-data"
	}
}

// Field returns the field with the given name, or InvalidField if not found.
func (fs *FieldSet[T]) Field(name string) Field {
	f, ok := fs.fields[name]
	if !ok {
		return InvalidField
	}
	return f
}

// FieldFor returns the Field that corresponds to the given pointer into
// the decoded Form struct, or InvalidField if the pointer is not a valid
// struct field.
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
	meta := getOrBuildStructMeta(tt)
	if meta == nil {
		return InvalidField
	}

	formTag, ok := meta.offsetToTag[offset]
	if !ok {
		return InvalidField
	}

	field, _ := fs.fields[formTag]
	return field
}

// AddFieldError appends a validation error message to the named field.
// If the field does not exist, the call is silently ignored.
func (fs *FieldSet[T]) AddFieldError(name, err string) {
	f, ok := fs.fields[name]
	if !ok {
		return
	}
	f.Errors = append(f.Errors, err)
	fs.fields[name] = f
}

// Fields returns all fields in the order they were added.
func (fs *FieldSet[T]) Fields() []Field {
	result := make([]Field, 0, len(fs.order))
	for _, name := range fs.order {
		result = append(result, fs.fields[name])
	}
	return result
}

// SetData decodes url.Values into the form struct, clears previous errors,
// copies field values, and re-runs validation. It marks the form as submitted.
func (fs *FieldSet[T]) SetData(values url.Values) error {
	fs.submitted = true
	decoded, err := Decode[T](values)
	if err != nil {
		fs.AddFormError(err.Error())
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

	errs := Validate(fs.Form)
	MapValidationErrors(fs, fs.Form, errs)
	return errs
}

// SetMultipartData decodes multipart form data into the form struct,
// populates file headers on file fields, copies uploaded filenames into
// the decoded struct, and re-runs validation. It marks the form as submitted.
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

	meta := getOrBuildStructMeta(rt)
	if meta == nil {
		return
	}

	for _, entry := range meta.fileIndices {
		field, ok := fs.fields[entry.formTag]
		if !ok || field.Type != "file" {
			continue
		}

		fv := rv.Field(entry.index)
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

// Valid reports whether the form has been submitted and has no errors.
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

// Submitted reports whether the form has been submitted.
func (fs *FieldSet[T]) Submitted() bool {
	return fs.submitted
}

// AddFormError appends an error message to the form-level error list.
func (fs *FieldSet[T]) AddFormError(msg string) {
	fs.errors = append(fs.errors, msg)
}

// Errors returns all form-level error messages.
func (fs *FieldSet[T]) Errors() []string {
	return fs.errors
}

// Encoding returns the form encoding type, typically "multipart/form-data"
// when file fields are present.
func (fs *FieldSet[T]) Encoding() string {
	return fs.encoding
}

// HasErrors reports whether the submitted form has any errors.
func (fs *FieldSet[T]) HasErrors() bool {
	if !fs.submitted {
		return false
	}
	return !fs.Valid()
}

// errPointerType is returned by FieldSetFrom when T is a pointer type.
var errPointerType = errors.New("form type cannot be a pointer")

// FieldSetFrom builds a FieldSet from struct tags of T and, if values is
// non-empty, decodes and validates the data. Pass nil for an empty FieldSet.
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

	meta := getOrBuildStructMeta(rt)
	for _, f := range meta.fields {
		fs.Add(cloneField(f))
	}

	if len(values) > 0 {
		return fs, fs.SetData(values)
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
