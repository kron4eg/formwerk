//nolint:testpackage,tagalign
package formwerk

import (
	"errors"
	"mime/multipart"
	"net/url"
	"reflect"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

type benchForm struct {
	Name      string   `form:"name" validate:"required,min=2"`
	Email     string   `form:"email" validate:"required,email"`
	Age       int      `form:"age" field:"type=number,label=Age" validate:"min=18"`
	Bio       string   `form:"bio" field:"type=textarea,rows=5,placeholder=Tell us about yourself"`
	Country   string   `form:"country" field:"type=select,options=us:United States|uk:United Kingdom|de:Germany|fr:France"`
	Avatar    string   `form:"avatar" field:"type=file,accept=image/*"`
	Subscribe bool     `form:"subscribe" field:"type=checkbox,label=Subscribe to newsletter"`
	Rating    int      `form:"rating" field:"type=number,min=1,max=5,label=Rating"`
	Tags      []string `form:"tags" field:"type=select,multiple,options=go:Go|rust:Rust|py:Python|js:JavaScript"`
	Website   string   `form:"website" field:"type=url,placeholder=https://example.com" validate:"url"`
	Token     string   `form:"token" field:"type=hidden"`
	Skipped   string   `form:"-"`
	NoTag     string
}

var benchValues = url.Values{
	"name":      {"John Doe"},
	"email":     {"john@example.com"},
	"age":       {"25"},
	"bio":       {"Hello world"},
	"country":   {"us"},
	"subscribe": {"true"},
	"rating":    {"4"},
	"tags":      {"go", "js"},
	"website":   {"https://example.com"},
	"token":     {"secret"},
}

var benchInvalidValues = url.Values{
	"name":  {"J"},
	"email": {"bad"},
	"age":   {"10"},
}

func BenchmarkFieldSetFrom_NoValues(b *testing.B) {
	for b.Loop() {
		_, err := FieldSetFrom[benchForm](nil)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFieldSetFrom_WithValues(b *testing.B) {
	for b.Loop() {
		_, err := FieldSetFrom[benchForm](benchValues)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFieldSetFrom_InvalidValues(b *testing.B) {
	for b.Loop() {
		_, err := FieldSetFrom[benchForm](benchInvalidValues)
		if err == nil {
			b.Fatal("expected error")
		}
	}
}

func BenchmarkMapValidationErrors(b *testing.B) {
	emptyForm := benchForm{}
	err := Validate(emptyForm)
	require.Error(b, err)

	b.ResetTimer()
	for b.Loop() {
		fs := NewFieldSet[benchForm]()
		for _, f := range cachedBenchFields() {
			fs.Add(*f)
		}
		MapValidationErrors(fs, emptyForm, err)
	}
}

func BenchmarkFieldFor(b *testing.B) {
	fs, err := FieldSetFrom[benchForm](nil)
	require.NoError(b, err)

	b.ResetTimer()
	for b.Loop() {
		_ = fs.FieldFor(&fs.Form.Name)
		_ = fs.FieldFor(&fs.Form.Email)
		_ = fs.FieldFor(&fs.Form.Age)
		_ = fs.FieldFor(&fs.Form.Country)
		_ = fs.FieldFor(&fs.Form.Website)
	}
}

func BenchmarkSetMultipartData(b *testing.B) {
	mpForm := &multipart.Form{
		Value: map[string][]string{
			"name":      {"John Doe"},
			"email":     {"john@example.com"},
			"age":       {"25"},
			"bio":       {"Hello"},
			"country":   {"us"},
			"subscribe": {"true"},
			"rating":    {"4"},
			"tags":      {"go"},
			"website":   {"https://example.com"},
			"token":     {"secret"},
		},
		File: map[string][]*multipart.FileHeader{
			"avatar": {{Filename: "photo.jpg", Size: 1234}},
		},
	}

	b.ResetTimer()
	for b.Loop() {
		fs, err := FieldSetFrom[benchForm](nil)
		if err != nil {
			b.Fatal(err)
		}
		if err := fs.SetMultipartData(mpForm); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBuildFieldState(b *testing.B) {
	rt := reflectStructType(benchForm{})
	require.NotNil(b, rt)

	fields := make([]reflect.StructField, 0)
	for f := range rt.Fields() {
		formTag := f.Tag.Get("form")
		if formTag == "" || formTag == "-" {
			continue
		}
		fields = append(fields, f)
	}

	b.ResetTimer()
	for b.Loop() {
		for _, f := range fields {
			_ = buildFieldState(f, f.Tag.Get("form"))
		}
	}
}

// validationMessage only accesses Tag() and Param() on validator.FieldError,
// so we use a real validation error.
func BenchmarkValidationMessage(b *testing.B) {
	form := benchForm{}
	err := Validate(form)
	var fErrs validator.ValidationErrors
	if err == nil || !errors.As(err, &fErrs) {
		b.Fatal("expected validation errors")
	}
	fe := fErrs[0]

	b.ResetTimer()
	for b.Loop() {
		_ = validationMessage(fe)
	}
}

func cachedBenchFields() []*Field {
	rt := reflectStructType(benchForm{})
	if rt == nil {
		return nil
	}
	var fields []*Field
	for f := range rt.Fields() {
		formTag := f.Tag.Get("form")
		if formTag == "" || formTag == "-" {
			continue
		}
		fields = append(fields, buildFieldState(f, formTag))
	}
	return fields
}
