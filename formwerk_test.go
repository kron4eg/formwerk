//nolint:testpackage,tagalign
package formwerk

import (
	"mime/multipart"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type simpleForm struct {
	Name string `form:"name" validate:"required,min=2"`
}

type fullForm struct {
	Name    string `form:"name" validate:"required,min=2"`
	Email   string `form:"email" validate:"required,email"`
	Age     int    `form:"age" field:"type=number,label=Age" validate:"min=18"`
	Bio     string `form:"bio" field:"type=textarea,rows=5"`
	Skipped string `form:"-"`
	NoTag   string
	Avatar  string `form:"avatar" field:"type=file"`
	Token   string `form:"token"`
}

type noValidateForm struct {
	Name string `form:"name"`
}

type pointerForm struct {
	Name string `form:"name"`
}

type fileUploadForm struct {
	Name   string `form:"name" validate:"required"`
	Avatar string `form:"avatar" field:"type=file,accept=image/*"`
}

type multiFileForm struct {
	Files []string `form:"files" field:"type=file,multiple"`
}

type fileFormRequired struct {
	Doc string `form:"doc" field:"type=file" validate:"required"`
}

func TestField(t *testing.T) {
	t.Run("NewField", func(t *testing.T) {
		f := NewField("text", "username", "Username")
		assert.Equal(t, "text", f.Type)
		assert.Equal(t, "username", f.Name)
		assert.Equal(t, "Username", f.Label)
	})

	t.Run("AddError", func(t *testing.T) {
		f := NewField("text", "name", "Name")
		assert.False(t, f.HasErrors())

		f.AddError("error one")
		assert.True(t, f.HasErrors())
		assert.Equal(t, []string{"error one"}, f.Errors)

		f.AddError("error two")
		assert.Equal(t, []string{"error one", "error two"}, f.Errors)
	})
}

func TestFieldSet(t *testing.T) {
	t.Run("NewFieldSet", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		assert.NotNil(t, fs)
		assert.False(t, fs.Submitted())
		assert.False(t, fs.Valid())
		assert.Empty(t, fs.Encoding())
		assert.Empty(t, fs.Fields())
	})

	t.Run("Add_and_Fields_order", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "first", Type: "text"})
		fs.Add(Field{Name: "second", Type: "email"})
		fs.Add(Field{Name: "third", Type: "password"})

		fields := fs.Fields()
		assert.Len(t, fields, 3)
		assert.Equal(t, "first", fields[0].Name)
		assert.Equal(t, "second", fields[1].Name)
		assert.Equal(t, "third", fields[2].Name)
	})

	t.Run("Field_lookup", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		f := fs.Field("name")
		assert.True(t, f.IsValid())
		assert.Equal(t, "text", f.Type)

		f = fs.Field("missing")
		assert.Equal(t, InvalidField, f)
	})

	t.Run("AddFieldError", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.AddFieldError("name", "required field")
		fs.AddFieldError("name", "too short")

		f := fs.Field("name")
		assert.Equal(t, []string{"required field", "too short"}, f.Errors)
	})

	t.Run("file_field_sets_encoding", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "avatar", Type: "file"})
		assert.Equal(t, "multipart/form-data", fs.Encoding())
	})

	t.Run("no_file_field_encoding_empty", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		assert.Empty(t, fs.Encoding())
	})

	t.Run("AddFormError_and_Errors", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.AddFormError("global error")
		fs.AddFormError("another error")
		assert.Equal(t, []string{"global error", "another error"}, fs.Errors())
	})
}

func TestSetData(t *testing.T) {
	t.Run("successful_decode_and_validate", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		vals := url.Values{"name": {"John"}}
		err := fs.SetData(vals)

		assert.NoError(t, err)
		assert.True(t, fs.Submitted())
		assert.True(t, fs.Valid())
		assert.False(t, fs.HasErrors())
		assert.Equal(t, "John", fs.Form.Name)

		f := fs.Field("name")
		assert.Equal(t, "John", f.Value)
	})

	t.Run("populates_field_values", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		vals := url.Values{"name": {"Alice"}}
		err := fs.SetData(vals)

		assert.NoError(t, err)
		f := fs.Field("name")
		assert.Equal(t, "Alice", f.Value)
	})

	t.Run("decode_failure_returns_error", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "age", Type: "number"})

		vals := url.Values{"age": {"notanumber"}}
		err := fs.SetData(vals)

		assert.Error(t, err)
		assert.False(t, fs.Submitted())
		assert.False(t, fs.Valid())
	})

	t.Run("populates_values_slice_for_multi_fields", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "colors", Type: "select", Multiple: true})

		vals := url.Values{"colors": {"red", "blue"}}
		err := fs.SetData(vals)

		assert.NoError(t, err)
		f := fs.Field("colors")
		assert.Equal(t, "red", f.Value)
		assert.Equal(t, []string{"red", "blue"}, f.Values)
	})

	t.Run("does_not_modify_form_on_decode_error", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "age", Type: "number"})
		fs.Form = fullForm{Name: "unchanged"}

		vals := url.Values{"age": {"notanumber"}}
		err := fs.SetData(vals)

		assert.Error(t, err)
		assert.Equal(t, "unchanged", fs.Form.Name,
			"Form should not be modified on decode error")
	})

	t.Run("validation_failure_returns_error", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		vals := url.Values{"name": {"J"}}
		err := fs.SetData(vals)

		assert.Error(t, err)
		assert.True(t, fs.Submitted())
		assert.False(t, fs.Valid())
		assert.True(t, fs.HasErrors())

		f := fs.Field("name")
		assert.Equal(t, "J", f.Value)
		assert.True(t, f.HasErrors())
	})

	t.Run("validation_failure_maps_field_errors", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "email", Type: "email"})
		fs.Add(Field{Name: "age", Type: "number"})

		vals := url.Values{
			"name":  {"J"},
			"email": {"bad-email"},
			"age":   {"10"},
		}
		err := fs.SetData(vals)

		assert.Error(t, err)
		assert.True(t, fs.Submitted())

		nameField := fs.Field("name")
		assert.True(t, nameField.HasErrors())

		emailField := fs.Field("email")
		assert.True(t, emailField.HasErrors())

		ageField := fs.Field("age")
		assert.True(t, ageField.HasErrors())
	})

	t.Run("valid_form_no_errors", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "email", Type: "email"})
		fs.Add(Field{Name: "age", Type: "number"})

		vals := url.Values{
			"name":  {"John"},
			"email": {"john@example.com"},
			"age":   {"25"},
		}
		err := fs.SetData(vals)

		assert.NoError(t, err)
		assert.True(t, fs.Valid())
		assert.False(t, fs.HasErrors())
	})

	t.Run("multiple_calls_reset_state", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		invalidVals := url.Values{"name": {"J"}}
		_ = fs.SetData(invalidVals)

		assert.False(t, fs.Valid())

		validVals := url.Values{"name": {"John"}}
		err := fs.SetData(validVals)

		assert.NoError(t, err)
		assert.True(t, fs.Valid())
	})
}

func TestSetMultipartData(t *testing.T) {
	t.Run("single_file_upload", func(t *testing.T) {
		fs := NewFieldSet[fileUploadForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "avatar", Type: "file"})

		form := &multipart.Form{
			Value: map[string][]string{"name": {"John"}},
			File: map[string][]*multipart.FileHeader{
				"avatar": {{Filename: "photo.jpg", Size: 1234}},
			},
		}

		err := fs.SetMultipartData(form)
		assert.NoError(t, err)
		assert.True(t, fs.Submitted())
		assert.True(t, fs.Valid())

		avatarField := fs.Field("avatar")
		assert.Len(t, avatarField.FileHeaders, 1)
		assert.Equal(t, "photo.jpg", avatarField.FileHeaders[0].Filename)
		assert.Equal(t, int64(1234), avatarField.FileHeaders[0].Size)
		assert.Equal(t, "John", fs.Form.Name)
		assert.Equal(t, "photo.jpg", fs.Form.Avatar)
	})

	t.Run("multiple_file_upload", func(t *testing.T) {
		fs := NewFieldSet[multiFileForm]()
		fs.Add(Field{Name: "files", Type: "file", Multiple: true})

		form := &multipart.Form{
			Value: map[string][]string{},
			File: map[string][]*multipart.FileHeader{
				"files": {
					{Filename: "file1.txt", Size: 100},
					{Filename: "file2.txt", Size: 200},
				},
			},
		}

		err := fs.SetMultipartData(form)
		assert.NoError(t, err)
		assert.True(t, fs.Valid())

		field := fs.Field("files")
		assert.Len(t, field.FileHeaders, 2)
		assert.Equal(t, "file1.txt", field.FileHeaders[0].Filename)
		assert.Equal(t, "file2.txt", field.FileHeaders[1].Filename)
		assert.Equal(t, []string{"file1.txt", "file2.txt"}, fs.Form.Files)
	})

	t.Run("no_file_uploaded", func(t *testing.T) {
		fs := NewFieldSet[fileUploadForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "avatar", Type: "file"})

		form := &multipart.Form{
			Value: map[string][]string{"name": {"John"}},
			File:  map[string][]*multipart.FileHeader{},
		}

		err := fs.SetMultipartData(form)
		assert.NoError(t, err)

		avatarField := fs.Field("avatar")
		assert.Nil(t, avatarField.FileHeaders)
		assert.Empty(t, fs.Form.Avatar)
	})

	t.Run("file_field_required_no_upload", func(t *testing.T) {
		fs := NewFieldSet[fileFormRequired]()
		fs.Add(Field{Name: "doc", Type: "file", Required: true})

		form := &multipart.Form{
			Value: map[string][]string{},
			File:  map[string][]*multipart.FileHeader{},
		}

		err := fs.SetMultipartData(form)
		assert.Error(t, err)
		assert.True(t, fs.Submitted())
		assert.False(t, fs.Valid())

		docField := fs.Field("doc")
		assert.True(t, docField.HasErrors())
	})

	t.Run("decode_failure_returns_error", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "age", Type: "number"})
		fs.Add(Field{Name: "avatar", Type: "file"})

		form := &multipart.Form{
			Value: map[string][]string{"age": {"notanumber"}},
			File:  map[string][]*multipart.FileHeader{},
		}

		err := fs.SetMultipartData(form)
		assert.Error(t, err)
		assert.False(t, fs.Submitted())
	})

	t.Run("does_not_modify_form_on_decode_error", func(t *testing.T) {
		fs := NewFieldSet[fullForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "age", Type: "number"})
		fs.Add(Field{Name: "avatar", Type: "file"})
		fs.Form = fullForm{Name: "unchanged"}

		form := &multipart.Form{
			Value: map[string][]string{"age": {"notanumber"}},
			File:  map[string][]*multipart.FileHeader{},
		}

		err := fs.SetMultipartData(form)
		assert.Error(t, err)
		assert.Equal(t, "unchanged", fs.Form.Name)
	})

	t.Run("multiple_calls_reset_state", func(t *testing.T) {
		fs := NewFieldSet[fileUploadForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.Add(Field{Name: "avatar", Type: "file"})

		first := &multipart.Form{
			Value: map[string][]string{"name": {""}},
			File: map[string][]*multipart.FileHeader{
				"avatar": {{Filename: "first.jpg"}},
			},
		}
		_ = fs.SetMultipartData(first)

		avatarField := fs.Field("avatar")
		assert.Len(t, avatarField.FileHeaders, 1)
		assert.Equal(t, "first.jpg", avatarField.FileHeaders[0].Filename)
		assert.False(t, fs.Valid())

		second := &multipart.Form{
			Value: map[string][]string{"name": {"John"}},
			File:  map[string][]*multipart.FileHeader{},
		}
		err := fs.SetMultipartData(second)
		assert.NoError(t, err)

		avatarField = fs.Field("avatar")
		assert.Nil(t, avatarField.FileHeaders)
		assert.Empty(t, avatarField.Errors)
		assert.Equal(t, "John", fs.Form.Name)
	})
}

func TestFieldSetFrom(t *testing.T) {
	t.Run("builds_fields_from_struct_tags", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)

		assert.NoError(t, err)
		assert.NotNil(t, fs)
		assert.False(t, fs.Submitted())

		f := fs.Field("name")
		assert.Equal(t, "name", f.Name)
		assert.Equal(t, "text", f.Type)

		f = fs.Field("email")
		assert.Equal(t, "text", f.Type)

		f = fs.Field("age")
		assert.Equal(t, "number", f.Type)
		assert.Equal(t, "Age", f.Label)

		f = fs.Field("bio")
		assert.Equal(t, "textarea", f.Type)
		assert.Equal(t, 5, f.Rows)

		f = fs.Field("avatar")
		assert.Equal(t, "file", f.Type)

		f = fs.Field("token")
		assert.Equal(t, "text", f.Type)
	})

	t.Run("skips_form_dash", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)

		assert.NoError(t, err)
		f := fs.Field("Skipped")
		assert.False(t, f.IsValid())
	})

	t.Run("skips_no_tag", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)

		assert.NoError(t, err)
		f := fs.Field("NoTag")
		assert.False(t, f.IsValid())
	})

	t.Run("required_from_validate_tag", func(t *testing.T) {
		fs, err := FieldSetFrom[simpleForm](nil)

		assert.NoError(t, err)
		f := fs.Field("name")
		assert.True(t, f.Required)
	})

	t.Run("file_field_sets_encoding_in_from", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)

		assert.NoError(t, err)
		assert.Equal(t, "multipart/form-data", fs.Encoding())
	})

	t.Run("successful_with_values", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](url.Values{
			"name":  {"John"},
			"email": {"john@example.com"},
			"age":   {"25"},
			"bio":   {"Hello"},
			"token": {"abc"},
		})

		assert.NoError(t, err)
		assert.True(t, fs.Valid())
		assert.Equal(t, "John", fs.Form.Name)
		assert.Equal(t, "john@example.com", fs.Form.Email)
		assert.Equal(t, 25, fs.Form.Age)
	})

	t.Run("validation_failure_with_values", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](url.Values{
			"name":  {"J"},
			"email": {"bad"},
			"age":   {"10"},
		})

		assert.Error(t, err)
		assert.NotNil(t, fs)
		assert.True(t, fs.Submitted())
		assert.False(t, fs.Valid())

		nameF := fs.Field("name")
		assert.True(t, nameF.HasErrors())
		assert.Equal(t, "J", nameF.Value)
	})

	t.Run("decode_failure_with_values", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](url.Values{
			"age": {"notanumber"},
		})

		assert.Error(t, err)
		assert.NotNil(t, fs)
		assert.True(t, fs.Submitted())
	})

	t.Run("empty_values_no_submission", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)

		assert.NoError(t, err)
		assert.False(t, fs.Submitted())
		assert.False(t, fs.Valid())
	})

	t.Run("pointer_type_rejected", func(t *testing.T) {
		fs, err := FieldSetFrom[*pointerForm](nil)

		assert.Error(t, err)
		assert.NotNil(t, fs)
		assert.Empty(t, fs.Fields())
	})

	t.Run("non_struct_type_returns_empty", func(t *testing.T) {
		fs, err := FieldSetFrom[int](nil)

		assert.NoError(t, err)
		assert.NotNil(t, fs)
		assert.Empty(t, fs.Fields())
	})
}

func TestFieldSetValid(t *testing.T) {
	t.Run("not_submitted_returns_false", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		assert.False(t, fs.Valid())
	})

	t.Run("submitted_with_no_errors_returns_true", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		_ = fs.SetData(url.Values{"name": {"John"}})

		assert.True(t, fs.Valid())
	})

	t.Run("field_errors_make_invalid", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		_ = fs.SetData(url.Values{"name": {"John"}})
		fs.AddFieldError("name", "some error")

		assert.False(t, fs.Valid())
	})

	t.Run("form_errors_make_invalid", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		_ = fs.SetData(url.Values{"name": {"John"}})
		fs.AddFormError("global error")

		assert.False(t, fs.Valid())
	})

	t.Run("HasErrors_returns_false_when_not_submitted", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		fs.AddFieldError("name", "error")

		assert.False(t, fs.HasErrors())
	})

	t.Run("HasErrors_returns_true_when_submitted_with_errors", func(t *testing.T) {
		fs := NewFieldSet[noValidateForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		_ = fs.SetData(url.Values{"name": {"John"}})
		fs.AddFormError("something wrong")

		assert.True(t, fs.HasErrors())
	})
}

func TestFieldTagParsing(t *testing.T) {
	t.Run("all_tag_fields_part1", func(t *testing.T) {
		type taggedForm struct {
			Field string `form:"field" field:"type=number,label=Field,placeholder=Val,help=Help,autocomplete=off,min=1,max=100"`
		}

		fs, err := FieldSetFrom[taggedForm](nil)
		require.NoError(t, err)
		f := fs.Field("field")
		require.True(t, f.IsValid())

		assert.Equal(t, "number", f.Type)
		assert.Equal(t, "Field", f.Label)
		assert.Equal(t, "Val", f.Placeholder)
		assert.Equal(t, "Help", f.HelpText)
		assert.Equal(t, "off", f.Autocomplete)
		assert.Equal(t, "1", f.Min)
		assert.Equal(t, "100", f.Max)
	})

	t.Run("all_tag_fields_part2", func(t *testing.T) {
		type taggedForm struct {
			Field string `form:"field" field:"step=5,pattern=[0-9]+,accept=image/*,rows=10,multiple"`
		}

		fs, err := FieldSetFrom[taggedForm](nil)
		require.NoError(t, err)
		f := fs.Field("field")
		require.True(t, f.IsValid())

		assert.Equal(t, "5", f.Step)
		assert.Equal(t, "[0-9]+", f.Pattern)
		assert.Equal(t, "image/*", f.Accept)
		assert.Equal(t, 10, f.Rows)
		assert.True(t, f.Multiple)
	})

	t.Run("multiple_with_true_value", func(t *testing.T) {
		type taggedForm struct {
			Field string `form:"f" field:"multiple=true"`
		}
		fs, err := FieldSetFrom[taggedForm](nil)
		require.NoError(t, err)
		f := fs.Field("f")
		require.True(t, f.IsValid())
		assert.True(t, f.Multiple)
	})

	t.Run("multiple_with_false_value", func(t *testing.T) {
		type taggedForm struct {
			Field string `form:"f" field:"multiple=false"`
		}
		fs, err := FieldSetFrom[taggedForm](nil)
		require.NoError(t, err)
		f := fs.Field("f")
		require.True(t, f.IsValid())
		assert.False(t, f.Multiple)
	})

	t.Run("options_parsing", func(t *testing.T) {
		type selectForm struct {
			Country string `form:"country" field:"type=select,options=us:United States|uk:United Kingdom|de:Germany"`
		}

		fs, err := FieldSetFrom[selectForm](nil)
		require.NoError(t, err)
		f := fs.Field("country")
		require.True(t, f.IsValid())

		assert.Len(t, f.Options, 3)
		assert.Equal(t, "us", f.Options[0].Value)
		assert.Equal(t, "United States", f.Options[0].Label)
		assert.Equal(t, "uk", f.Options[1].Value)
		assert.Equal(t, "United Kingdom", f.Options[1].Label)
		assert.Equal(t, "de", f.Options[2].Value)
		assert.Equal(t, "Germany", f.Options[2].Label)
	})

	t.Run("unknown_tag_key_ignored", func(t *testing.T) {
		type unknownTagForm struct {
			Field string `form:"field" field:"unknown=value,type=text"`
		}

		fs, err := FieldSetFrom[unknownTagForm](nil)
		require.NoError(t, err)
		f := fs.Field("field")
		require.True(t, f.IsValid())

		assert.Equal(t, "text", f.Type)
	})

	t.Run("empty_field_tag", func(t *testing.T) {
		type emptyTagForm struct {
			Field string `form:"field" field:""`
		}

		fs, err := FieldSetFrom[emptyTagForm](nil)
		require.NoError(t, err)
		f := fs.Field("field")
		require.True(t, f.IsValid())

		assert.Equal(t, "text", f.Type)
		assert.Equal(t, "field", f.Label)
	})
}

func TestSplitKV(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantKey string
		wantVal string
	}{
		{"with_value", "key=value", "key", "value"},
		{"no_equals", "key", "key", ""},
		{"spaces_around_equals", " key = value ", "key", "value"},
		{"value_with_spaces", "key= value with spaces ", "key", "value with spaces"},
		{"empty_value", "key=", "key", ""},
		{"empty_key", "=value", "", "value"},
		{"equals_in_value", "key=val=ue", "key", "val=ue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, val := splitKV(tt.input)
			assert.Equal(t, tt.wantKey, key)
			assert.Equal(t, tt.wantVal, val)
		})
	}
}

func TestParseOptions(t *testing.T) {
	t.Run("standard_format", func(t *testing.T) {
		opts := parseOptions("us:United States|uk:United Kingdom")
		assert.Len(t, opts, 2)
		assert.Equal(t, "us", opts[0].Value)
		assert.Equal(t, "United States", opts[0].Label)
		assert.Equal(t, "uk", opts[1].Value)
		assert.Equal(t, "United Kingdom", opts[1].Label)
	})

	t.Run("single_option", func(t *testing.T) {
		opts := parseOptions("yes:Yes")
		assert.Len(t, opts, 1)
	})

	t.Run("value_only_no_colon", func(t *testing.T) {
		opts := parseOptions("us|uk")
		assert.Empty(t, opts)
	})

	t.Run("empty_string", func(t *testing.T) {
		opts := parseOptions("")
		assert.Empty(t, opts)
	})

	t.Run("spaces_trimmed", func(t *testing.T) {
		opts := parseOptions(" us : United States | uk : United Kingdom ")
		assert.Len(t, opts, 2)
		assert.Equal(t, "us", opts[0].Value)
		assert.Equal(t, "United States", opts[0].Label)
		assert.Equal(t, "uk", opts[1].Value)
		assert.Equal(t, "United Kingdom", opts[1].Label)
	})

	t.Run("colon_in_label", func(t *testing.T) {
		opts := parseOptions("key:Label: with colons")
		assert.Len(t, opts, 1)
		assert.Equal(t, "key", opts[0].Value)
		assert.Equal(t, "Label: with colons", opts[0].Label)
	})
}

func TestTagHasKeyword(t *testing.T) {
	t.Run("has_keyword", func(t *testing.T) {
		assert.True(t, tagHasKeyword("required,min=3", "required"))
	})

	t.Run("does_not_have", func(t *testing.T) {
		assert.False(t, tagHasKeyword("min=3,max=10", "required"))
	})

	t.Run("whitespace_around", func(t *testing.T) {
		assert.True(t, tagHasKeyword(" min=3 , required , max=10 ", "required"))
	})

	t.Run("empty_tag", func(t *testing.T) {
		assert.False(t, tagHasKeyword("", "required"))
	})

	t.Run("partial_match", func(t *testing.T) {
		assert.False(t, tagHasKeyword("required_if", "required"))
	})
}

func TestValidationMessage(t *testing.T) {
	fs, _ := FieldSetFrom[simpleForm](nil)
	_ = fs.SetData(url.Values{"name": {""}})

	f := fs.Field("name")
	require.NotEmpty(t, f.Errors)

	t.Run("generates_message", func(t *testing.T) {
		assert.NotEmpty(t, f.Errors[0])
	})

	t.Run("required_field_has_message", func(t *testing.T) {
		_ = fs.SetData(url.Values{"name": {""}})
		f := fs.Field("name")
		require.NotEmpty(t, f.Errors)
		assert.Contains(t, f.Errors[0], "required")
	})
}

func TestValidate(t *testing.T) {
	t.Run("valid_returns_nil", func(t *testing.T) {
		err := Validate(simpleForm{Name: "John"})
		assert.NoError(t, err)
	})

	t.Run("invalid_returns_error", func(t *testing.T) {
		err := Validate(simpleForm{Name: ""})
		assert.Error(t, err)
	})
}

func TestDecode(t *testing.T) {
	t.Run("decodes_values", func(t *testing.T) {
		vals := url.Values{"name": {"Alice"}}
		form, err := Decode[simpleForm](vals)
		assert.NoError(t, err)
		assert.Equal(t, "Alice", form.Name)
	})

	t.Run("invalid_type_returns_error", func(t *testing.T) {
		vals := url.Values{"age": {"notanumber"}}
		_, err := Decode[fullForm](vals)
		assert.Error(t, err)
	})
}

func TestMapValidationErrors(t *testing.T) {
	t.Run("nil_error_returns_false", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		result := MapValidationErrors(fs, simpleForm{Name: "John"}, nil)
		assert.False(t, result)
	})

	t.Run("non_validation_error_returns_false", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})
		result := MapValidationErrors(fs, simpleForm{}, assert.AnError)
		assert.False(t, result)
	})

	t.Run("maps_validation_errors_to_fields", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		err := Validate(simpleForm{Name: ""})
		require.Error(t, err)

		result := MapValidationErrors(fs, simpleForm{Name: ""}, err)
		assert.True(t, result)

		f := fs.Field("name")
		assert.True(t, f.HasErrors())
	})

	t.Run("unmapped_field_in_validation", func(t *testing.T) {
		type twoFieldsForm struct {
			Name  string `form:"name" validate:"required"`
			Other string `validate:"required"`
		}

		fs := NewFieldSet[twoFieldsForm]()
		fs.Add(Field{Name: "name", Type: "text"})

		err := Validate(twoFieldsForm{})

		result := MapValidationErrors(fs, twoFieldsForm{}, err)
		assert.True(t, result)

		f := fs.Field("name")
		assert.True(t, f.HasErrors())
	})

	t.Run("nil_data_type_returns_false", func(t *testing.T) {
		fs := NewFieldSet[simpleForm]()
		result := MapValidationErrors(fs, nil, assert.AnError)
		assert.False(t, result)
	})
}

func TestReflectStructType(t *testing.T) {
	type testStruct struct {
		Field string
	}

	t.Run("struct_value", func(t *testing.T) {
		rt := reflectStructType(testStruct{})
		assert.NotNil(t, rt)
	})

	t.Run("struct_pointer", func(t *testing.T) {
		rt := reflectStructType(&testStruct{})
		assert.Nil(t, rt)
	})

	t.Run("non_struct", func(t *testing.T) {
		rt := reflectStructType(42)
		assert.Nil(t, rt)
	})

	t.Run("map_type", func(t *testing.T) {
		rt := reflectStructType(map[string]string{})
		assert.Nil(t, rt)
	})
}

func TestBuildFieldState(t *testing.T) {
	t.Run("basic_field", func(t *testing.T) {
		type testStruct struct {
			Name string `form:"username" field:"type=text,label=Username"`
		}

		rt := reflectStructType(testStruct{})
		require.NotNil(t, rt)

		f, ok := rt.FieldByName("Name")
		require.True(t, ok)

		fieldState := buildFieldState(f, "username")
		assert.Equal(t, "username", fieldState.Name)
		assert.Equal(t, "text", fieldState.Type)
		assert.Equal(t, "Username", fieldState.Label)
	})

	t.Run("default_text_type", func(t *testing.T) {
		type testStruct struct {
			Field string `form:"field"`
		}

		rt := reflectStructType(testStruct{})
		require.NotNil(t, rt)

		f, _ := rt.FieldByName("Field")
		fieldState := buildFieldState(f, "field")
		assert.Equal(t, "text", fieldState.Type)
		assert.Equal(t, "field", fieldState.Label)
	})
}

func TestFieldFor(t *testing.T) {
	t.Run("returns field for valid struct pointer", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.Name)
		assert.True(t, f.IsValid())
		assert.Equal(t, "name", f.Name)
		assert.Equal(t, "text", f.Type)
	})

	t.Run("returns field for email", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.Email)
		assert.True(t, f.IsValid())
		assert.Equal(t, "email", f.Name)
	})

	t.Run("returns field for age with correct type", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.Age)
		assert.True(t, f.IsValid())
		assert.Equal(t, "age", f.Name)
		assert.Equal(t, "number", f.Type)
		assert.Equal(t, "Age", f.Label)
	})

	t.Run("returns InvalidField for skipped form dash field", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.Skipped)
		assert.False(t, f.IsValid())
		assert.Equal(t, "", f.Name)
	})

	t.Run("returns InvalidField for field with no form tag", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.NoTag)
		assert.False(t, f.IsValid())
	})

	t.Run("returns InvalidField for nil pointer", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(nil)
		assert.False(t, f.IsValid())
	})

	t.Run("returns InvalidField for non-pointer", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor("string")
		assert.False(t, f.IsValid())
	})

	t.Run("returns InvalidField when pointer is not from form struct", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](nil)
		require.NoError(t, err)

		unrelated := "outside"
		f := fs.FieldFor(&unrelated)
		assert.False(t, f.IsValid())
	})

	t.Run("field has value after SetData", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](url.Values{
			"name":  {"John"},
			"email": {"john@example.com"},
			"age":   {"25"},
		})
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.Name)
		assert.True(t, f.IsValid())
		assert.Equal(t, "John", f.Value)

		f = fs.FieldFor(&fs.Form.Email)
		assert.Equal(t, "john@example.com", f.Value)
	})

	t.Run("field has errors after validation failure", func(t *testing.T) {
		fs, err := FieldSetFrom[fullForm](url.Values{
			"name":  {"J"},
			"email": {"bad"},
			"age":   {"10"},
		})
		assert.Error(t, err)

		f := fs.FieldFor(&fs.Form.Name)
		assert.True(t, f.IsValid())
		assert.True(t, f.HasErrors())
	})

	t.Run("multiple fields same type resolved correctly", func(t *testing.T) {
		type multiStringForm struct {
			FirstName string `form:"first_name" validate:"required"`
			LastName  string `form:"last_name" validate:"required"`
		}

		fs, err := FieldSetFrom[multiStringForm](nil)
		require.NoError(t, err)

		f := fs.FieldFor(&fs.Form.FirstName)
		assert.True(t, f.IsValid())
		assert.Equal(t, "first_name", f.Name)

		f = fs.FieldFor(&fs.Form.LastName)
		assert.True(t, f.IsValid())
		assert.Equal(t, "last_name", f.Name)
	})
}

func TestInvalidField(t *testing.T) {
	t.Run("zero value Field is not valid", func(t *testing.T) {
		var f Field
		assert.False(t, f.IsValid())
	})

	t.Run("InvalidField sentinel is not valid", func(t *testing.T) {
		assert.False(t, InvalidField.IsValid())
	})

	t.Run("normal field is valid", func(t *testing.T) {
		f := NewField("text", "name", "Name")
		assert.True(t, f.IsValid())
	})
}
