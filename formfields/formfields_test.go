package formfields

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/kron4eg/formwerk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderToString(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf strings.Builder
	require.NoError(t, c.Render(context.Background(), &buf))
	return buf.String()
}

func field(name, typ string) formwerk.Field {
	return formwerk.Field{Name: name, Type: typ}
}

func fieldWithLabel(name, typ, label string) formwerk.Field {
	f := field(name, typ)
	f.Label = label
	return f
}

func TestTextField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := field("username", "text")
		f.Value = "john"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `<input type="text"`)
		assert.Contains(t, html, `name="username"`)
		assert.Contains(t, html, `id="username"`)
		assert.Contains(t, html, `value="john"`)
		assert.Contains(t, html, `<div class="form-field">`)
		assert.NotContains(t, html, `<label`)
		assert.NotContains(t, html, `aria-invalid`)
		assert.NotContains(t, html, `form-error`)
		assert.NotContains(t, html, `form-help`)
	})

	t.Run("with_label", func(t *testing.T) {
		f := fieldWithLabel("username", "text", "Username")
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `<label for="username">Username</label>`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("username", "text")
		f.Required = true
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("username", "text")
		f.Placeholder = "Enter name"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `placeholder="Enter name"`)
	})

	t.Run("placeholder_empty", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		assert.NotContains(t, html, "placeholder=")
	})

	t.Run("autocomplete", func(t *testing.T) {
		f := field("username", "text")
		f.Autocomplete = "username"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `autocomplete="username"`)
	})

	t.Run("autocomplete_empty", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		assert.NotContains(t, html, "autocomplete=")
	})

	t.Run("pattern", func(t *testing.T) {
		f := field("username", "text")
		f.Pattern = "[a-z]+"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `pattern="[a-z]+"`)
	})

	t.Run("min_max_step", func(t *testing.T) {
		f := field("qty", "text")
		f.Min = "1"
		f.Max = "10"
		f.Step = "2"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `min="1"`)
		assert.Contains(t, html, `max="10"`)
		assert.Contains(t, html, `step="2"`)
	})

	t.Run("min_max_step_empty", func(t *testing.T) {
		f := field("qty", "text")
		html := renderToString(t, TextField(f))
		assert.NotContains(t, html, "min=")
		assert.NotContains(t, html, "max=")
		assert.NotContains(t, html, "step=")
	})

	t.Run("with_help", func(t *testing.T) {
		f := field("username", "text")
		f.HelpText = "Enter your username"
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `<p class="form-help" id="username-help">Enter your username</p>`)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("username", "text")
		f.Errors = []string{"Required field"}
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `aria-describedby="username-error"`)
		assert.Contains(t, html, `<p class="form-error" id="username-error" role="alert">Required field</p>`)
	})

	t.Run("with_errors_no_errors", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		assert.NotContains(t, html, `aria-invalid`)
		assert.NotContains(t, html, `form-error`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("username", "text")
		f.Attrs = nil
		html := renderToString(t, TextField(f))
		assert.NotContains(t, html, "data-custom")
	})

	t.Run("custom_attrs", func(t *testing.T) {
		f := field("username", "text")
		f.Attrs = map[string]any{"data-test": "value", "data-role": "input"}
		html := renderToString(t, TextField(f))
		assert.Contains(t, html, `data-test="value"`)
		assert.Contains(t, html, `data-role="input"`)
	})
}

func TestEmailField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("email", "email", "Email")
		f.Value = "a@b.com"
		html := renderToString(t, EmailField(f))
		assert.Contains(t, html, `<input type="email"`)
		assert.Contains(t, html, `name="email"`)
		assert.Contains(t, html, `value="a@b.com"`)
		assert.Contains(t, html, `<label for="email">Email</label>`)
		assert.Contains(t, html, `<div class="form-field">`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("email", "email")
		f.Required = true
		html := renderToString(t, EmailField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("email", "email")
		f.Placeholder = "you@example.com"
		html := renderToString(t, EmailField(f))
		assert.Contains(t, html, `placeholder="you@example.com"`)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("email", "email")
		f.Errors = []string{"Invalid email"}
		html := renderToString(t, EmailField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="email-error" role="alert">Invalid email</p>`)
	})

	t.Run("with_help", func(t *testing.T) {
		f := field("email", "email")
		f.HelpText = "We won't spam you"
		html := renderToString(t, EmailField(f))
		assert.Contains(t, html, `We won&#39;t spam you`)
	})
}

func TestPasswordField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("password", "password", "Password")
		html := renderToString(t, PasswordField(f))
		assert.Contains(t, html, `<input type="password"`)
		assert.Contains(t, html, `name="password"`)
		assert.Contains(t, html, `<label for="password">Password</label>`)
		assert.NotContains(t, html, `value=`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("password", "password")
		f.Required = true
		html := renderToString(t, PasswordField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("password", "password")
		f.Placeholder = "Min 8 characters"
		html := renderToString(t, PasswordField(f))
		assert.Contains(t, html, `placeholder="Min 8 characters"`)
	})

	t.Run("autocomplete", func(t *testing.T) {
		f := field("password", "password")
		f.Autocomplete = "current-password"
		html := renderToString(t, PasswordField(f))
		assert.Contains(t, html, `autocomplete="current-password"`)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("password", "password")
		f.Errors = []string{"Too short"}
		html := renderToString(t, PasswordField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="password-error" role="alert">Too short</p>`)
	})
}

func TestNumberField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("age", "number", "Age")
		f.Value = "25"
		html := renderToString(t, NumberField(f))
		assert.Contains(t, html, `<input type="number"`)
		assert.Contains(t, html, `name="age"`)
		assert.Contains(t, html, `value="25"`)
		assert.Contains(t, html, `<label for="age">Age</label>`)
	})

	t.Run("min_max_step", func(t *testing.T) {
		f := field("age", "number")
		f.Min = "18"
		f.Max = "120"
		f.Step = "1"
		html := renderToString(t, NumberField(f))
		assert.Contains(t, html, `min="18"`)
		assert.Contains(t, html, `max="120"`)
		assert.Contains(t, html, `step="1"`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("age", "number")
		f.Required = true
		html := renderToString(t, NumberField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("age", "number")
		f.Placeholder = "Your age"
		html := renderToString(t, NumberField(f))
		assert.Contains(t, html, `placeholder="Your age"`)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("age", "number")
		f.Errors = []string{"Must be at least 18"}
		html := renderToString(t, NumberField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="age-error" role="alert">Must be at least 18</p>`)
	})
}

func TestDateField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("dob", "date", "Date of Birth")
		f.Value = "2024-01-15"
		html := renderToString(t, DateField(f))
		assert.Contains(t, html, `<input type="date"`)
		assert.Contains(t, html, `name="dob"`)
		assert.Contains(t, html, `value="2024-01-15"`)
		assert.Contains(t, html, `<label for="dob">Date of Birth</label>`)
	})

	t.Run("min_max", func(t *testing.T) {
		f := field("dob", "date")
		f.Min = "1900-01-01"
		f.Max = "2024-12-31"
		html := renderToString(t, DateField(f))
		assert.Contains(t, html, `min="1900-01-01"`)
		assert.Contains(t, html, `max="2024-12-31"`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("dob", "date")
		f.Required = true
		html := renderToString(t, DateField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("no_placeholder_autocomplete", func(t *testing.T) {
		f := field("dob", "date")
		f.Placeholder = "ignored"
		f.Autocomplete = "ignored"
		html := renderToString(t, DateField(f))
		assert.NotContains(t, html, "placeholder=")
		assert.NotContains(t, html, "autocomplete=")
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("dob", "date")
		f.Errors = []string{"Invalid date"}
		html := renderToString(t, DateField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="dob-error" role="alert">Invalid date</p>`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("dob", "date")
		f.Attrs = nil
		html := renderToString(t, DateField(f))
		assert.NotContains(t, html, "fs.Attrs")
	})
}

func TestSelectField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("country", "select", "Country")
		f.Options = []formwerk.Option{
			{Value: "us", Label: "United States"},
			{Value: "uk", Label: "United Kingdom"},
		}
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, `<select name="country"`)
		assert.Contains(t, html, `<label for="country">Country</label>`)
		assert.Contains(t, html, `<option value="us">United States</option>`)
		assert.Contains(t, html, `<option value="uk">United Kingdom</option>`)
	})

	t.Run("selected", func(t *testing.T) {
		f := field("country", "select")
		f.Value = "uk"
		f.Options = []formwerk.Option{
			{Value: "us", Label: "United States"},
			{Value: "uk", Label: "United Kingdom"},
		}
		html := renderToString(t, SelectField(f))
		assert.NotContains(t, html, `<option value="us" selected>`)
		assert.Contains(t, html, `<option value="uk" selected>`)
	})

	t.Run("required", func(t *testing.T) {
		f := field("country", "select")
		f.Required = true
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("multiple", func(t *testing.T) {
		f := field("country", "select")
		f.Multiple = true
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, " multiple")
	})

	t.Run("multiple_selected_values", func(t *testing.T) {
		f := field("colors", "select")
		f.Multiple = true
		f.Values = []string{"red", "blue"}
		f.Options = []formwerk.Option{
			{Value: "red", Label: "Red"},
			{Value: "green", Label: "Green"},
			{Value: "blue", Label: "Blue"},
		}
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, `<option value="red" selected>Red</option>`)
		assert.Contains(t, html, `<option value="blue" selected>Blue</option>`)
		assert.NotContains(t, html, `<option value="green" selected`)
	})

	t.Run("multiple_false", func(t *testing.T) {
		f := field("country", "select")
		html := renderToString(t, SelectField(f))
		assert.NotContains(t, html, "multiple=")
		assert.NotContains(t, html, " multiple")
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("country", "select")
		f.Errors = []string{"Please select a country"}
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="country-error" role="alert">Please select a country</p>`)
	})

	t.Run("empty_options", func(t *testing.T) {
		f := field("country", "select")
		html := renderToString(t, SelectField(f))
		assert.Contains(t, html, `<select name="country"`)
		assert.NotContains(t, html, `<option`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("country", "select")
		f.Attrs = nil
		html := renderToString(t, SelectField(f))
		assert.NotContains(t, html, "fs.Attrs")
	})
}

func TestTextareaField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("bio", "textarea", "Bio")
		f.Value = "Hello world"
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, `<textarea name="bio"`)
		assert.Contains(t, html, `<label for="bio">Bio</label>`)
		assert.Contains(t, html, `>Hello world</textarea>`)
	})

	t.Run("rows", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Rows = 5
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, `rows="5"`)
	})

	t.Run("rows_zero", func(t *testing.T) {
		f := field("bio", "textarea")
		html := renderToString(t, TextareaField(f))
		assert.NotContains(t, html, "rows=")
	})

	t.Run("required", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Required = true
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Placeholder = "Tell us about yourself"
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, `placeholder="Tell us about yourself"`)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Errors = []string{"Bio is too long"}
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="bio-error" role="alert">Bio is too long</p>`)
	})

	t.Run("empty_value", func(t *testing.T) {
		f := field("bio", "textarea")
		html := renderToString(t, TextareaField(f))
		assert.Contains(t, html, `></textarea>`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Attrs = nil
		html := renderToString(t, TextareaField(f))
		assert.NotContains(t, html, "fs.Attrs")
	})
}

func TestCheckboxField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("agree", "checkbox", "I agree")
		html := renderToString(t, CheckboxField(f))
		assert.Contains(t, html, `<input type="checkbox"`)
		assert.Contains(t, html, `name="agree"`)
		assert.Contains(t, html, `value="true"`)
		assert.Contains(t, html, `<label for="agree">I agree</label>`)
		assert.Contains(t, html, `<div class="form-field-checkbox">`)
	})

	t.Run("checked", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Value = "true"
		html := renderToString(t, CheckboxField(f))
		assert.Contains(t, html, " checked")
	})

	t.Run("unchecked", func(t *testing.T) {
		f := field("agree", "checkbox")
		html := renderToString(t, CheckboxField(f))
		assert.NotContains(t, html, "checked")
	})

	t.Run("required", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Required = true
		html := renderToString(t, CheckboxField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("label_after_input", func(t *testing.T) {
		f := fieldWithLabel("agree", "checkbox", "I agree")
		html := renderToString(t, CheckboxField(f))
		inputIdx := strings.Index(html, `<input type="checkbox"`)
		labelIdx := strings.Index(html, `<label for="agree"`)
		assert.True(t, inputIdx < labelIdx, "label should appear after input in checkbox")
	})

	t.Run("checkbox_css_class", func(t *testing.T) {
		f := field("agree", "checkbox")
		html := renderToString(t, CheckboxField(f))
		assert.Contains(t, html, "form-checkbox")
		assert.NotContains(t, html, "form-input")
	})

	t.Run("checkbox_css_with_error", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Errors = []string{"Required"}
		html := renderToString(t, CheckboxField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="agree-error" role="alert">Required</p>`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Attrs = nil
		html := renderToString(t, CheckboxField(f))
		assert.NotContains(t, html, "fs.Attrs")
	})
}

func TestFileField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("avatar", "file", "Avatar")
		html := renderToString(t, FileField(f))
		assert.Contains(t, html, `<input type="file"`)
		assert.Contains(t, html, `name="avatar"`)
		assert.Contains(t, html, `<label for="avatar">Avatar</label>`)
	})

	t.Run("accept", func(t *testing.T) {
		f := field("avatar", "file")
		f.Accept = "image/*,.pdf"
		html := renderToString(t, FileField(f))
		assert.Contains(t, html, `accept="image/*,.pdf"`)
	})

	t.Run("accept_empty", func(t *testing.T) {
		f := field("avatar", "file")
		html := renderToString(t, FileField(f))
		assert.NotContains(t, html, "accept=")
	})

	t.Run("multiple", func(t *testing.T) {
		f := field("photos", "file")
		f.Multiple = true
		html := renderToString(t, FileField(f))
		assert.Contains(t, html, " multiple")
	})

	t.Run("multiple_false", func(t *testing.T) {
		f := field("photos", "file")
		html := renderToString(t, FileField(f))
		assert.NotContains(t, html, "multiple=")
		assert.NotContains(t, html, " multiple")
	})

	t.Run("required", func(t *testing.T) {
		f := field("avatar", "file")
		f.Required = true
		html := renderToString(t, FileField(f))
		assert.Contains(t, html, " required")
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("avatar", "file")
		f.Errors = []string{"File is too large"}
		html := renderToString(t, FileField(f))
		assert.Contains(t, html, `aria-invalid="true"`)
		assert.Contains(t, html, `<p class="form-error" id="avatar-error" role="alert">File is too large</p>`)
	})

	t.Run("no_value_attribute", func(t *testing.T) {
		f := field("avatar", "file")
		f.Value = "ignored.txt"
		html := renderToString(t, FileField(f))
		assert.NotContains(t, html, `value=`)
	})
}

func TestHiddenField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token123"
		html := renderToString(t, HiddenField(f))
		assert.Contains(t, html, `<input type="hidden"`)
		assert.Contains(t, html, `name="csrf"`)
		assert.Contains(t, html, `value="token123"`)
		assert.NotContains(t, html, `class="form-field"`)
		assert.NotContains(t, html, `<label`)
		assert.NotContains(t, html, `form-error`)
	})

	t.Run("no_wrapper_no_label", func(t *testing.T) {
		f := fieldWithLabel("csrf", "hidden", "CSRF")
		html := renderToString(t, HiddenField(f))
		assert.NotContains(t, html, `<div class="form-field">`)
		assert.NotContains(t, html, `<label`)
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token"
		f.Attrs = nil
		html := renderToString(t, HiddenField(f))
		assert.NotContains(t, html, "data-custom")
	})

	t.Run("custom_attrs", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token"
		f.Attrs = map[string]any{"data-request-id": "abc123"}
		html := renderToString(t, HiddenField(f))
		assert.Contains(t, html, `data-request-id="abc123"`)
	})
}

type errorSummaryForm struct {
	Name string `form:"name"`
}

func TestErrorSummary(t *testing.T) {
	t.Run("unsubmitted", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		html := renderToString(t, ErrorSummary(fs))
		assert.Empty(t, html)
	})

	t.Run("with_errors", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		_ = fs.SetData(url.Values{"name": {"test"}})
		fs.AddFormError("Something went wrong")
		html := renderToString(t, ErrorSummary(fs))
		assert.Contains(t, html, `<div class="form-errors" role="alert">`)
		assert.Contains(t, html, `<li>Something went wrong</li>`)
	})

	t.Run("multiple_errors", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		_ = fs.SetData(url.Values{"name": {"test"}})
		fs.AddFormError("First error")
		fs.AddFormError("Second error")
		html := renderToString(t, ErrorSummary(fs))
		assert.Contains(t, html, `<li>First error</li>`)
		assert.Contains(t, html, `<li>Second error</li>`)
	})

	t.Run("structure", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		_ = fs.SetData(url.Values{"name": {"test"}})
		fs.AddFormError("An error occurred")
		html := renderToString(t, ErrorSummary(fs))
		assert.Contains(t, html, `<p>Please fix the following errors:</p>`)
		assert.Contains(t, html, `<ul>`)
		assert.Contains(t, html, `</ul>`)
	})

	t.Run("no_errors_after_submit_with_data", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		vals := url.Values{"name": {"valid"}}
		_ = fs.SetData(vals)
		html := renderToString(t, ErrorSummary(fs))
		assert.Empty(t, html)
	})
}

func TestInvalidField(t *testing.T) {
	invalid := formwerk.InvalidField

	t.Run("FieldWrapper_renders_error_block", func(t *testing.T) {
		html := renderToString(t, FieldWrapper(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.Contains(t, html, `background:#fff3cd`)
		assert.Contains(t, html, `border:2px dashed #dc3545`)
		assert.NotContains(t, html, `<input`)
		assert.NotContains(t, html, `<label`)
	})

	t.Run("FieldWrapper_valid_field_renders_normally", func(t *testing.T) {
		f := formwerk.Field{Name: "test", Type: "text", Label: "Test"}
		html := renderToString(t, FieldWrapper(f))
		assert.NotContains(t, html, "Invalid form field")
		assert.Contains(t, html, `<div class="form-field">`)
	})

	t.Run("TextField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, TextField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="text"`)
	})

	t.Run("EmailField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, EmailField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="email"`)
	})

	t.Run("PasswordField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, PasswordField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="password"`)
	})

	t.Run("NumberField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, NumberField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="number"`)
	})

	t.Run("DateField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, DateField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="date"`)
	})

	t.Run("SelectField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, SelectField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<select`)
	})

	t.Run("TextareaField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, TextareaField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<textarea`)
	})

	t.Run("CheckboxField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, CheckboxField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="checkbox"`)
	})

	t.Run("FileField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, FileField(invalid))
		assert.Contains(t, html, "Invalid form field")
		assert.NotContains(t, html, `<input type="file"`)
	})

	t.Run("HiddenField_renders_nothing", func(t *testing.T) {
		html := renderToString(t, HiddenField(invalid))
		assert.Empty(t, html)
	})
}

