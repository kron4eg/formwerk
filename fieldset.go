package formwerk

import "net/url"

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

func (fs *FieldSet[T]) AddFieldError(name string, err string) Field {
	f := fs.fields[name]
	f.Errors = append(f.Errors, err)
	fs.fields[name] = f
	return f
}

func (fs *FieldSet[T]) Fields() []Field {
	result := make([]Field, 0, len(fs.order))
	for _, name := range fs.order {
		result = append(result, fs.fields[name])
	}
	return result
}

func (fs *FieldSet[T]) SetData(values url.Values) error {
	fs.submitted = true

	for _, f := range fs.fields {
		f.Value = values.Get(f.Name)
		fs.fields[f.Name] = f
	}

	var err error
	fs.Form, err = Decode[T](values)
	if err != nil {
		return err
	}

	if errs := Validate(fs.Form); !MapValidationErrors(fs, fs.Form, errs) {
		return errs
	}

	return nil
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
