package formfields

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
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

func htmlDoc(t *testing.T, html string) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	require.NoError(t, err)
	return doc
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
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="text"]`).Length())
		assert.Equal(t, "username", doc.Find(`input[type="text"]`).AttrOr("name", ""))
		assert.Equal(t, "username", doc.Find(`input[type="text"]`).AttrOr("id", ""))
		assert.Equal(t, "john", doc.Find(`input[type="text"]`).AttrOr("value", ""))
		assert.NotZero(t, doc.Find(`div.form-field`).Length())
		assert.Zero(t, doc.Find("label").Length())
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("aria-invalid", ""))
		assert.Zero(t, doc.Find(".form-error").Length())
		assert.Zero(t, doc.Find(".form-help").Length())
	})

	t.Run("with_label", func(t *testing.T) {
		f := fieldWithLabel("username", "text", "Username")
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Username", doc.Find(`label[for="username"]`).Text())
	})

	t.Run("required", func(t *testing.T) {
		f := field("username", "text")
		f.Required = true
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="text"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("username", "text")
		f.Placeholder = "Enter name"
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Enter name", doc.Find(`input[type="text"]`).AttrOr("placeholder", ""))
	})

	t.Run("placeholder_empty", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("placeholder", ""))
	})

	t.Run("autocomplete", func(t *testing.T) {
		f := field("username", "text")
		f.Autocomplete = "username"
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "username", doc.Find(`input[type="text"]`).AttrOr("autocomplete", ""))
	})

	t.Run("autocomplete_empty", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("autocomplete", ""))
	})

	t.Run("pattern", func(t *testing.T) {
		f := field("username", "text")
		f.Pattern = "[a-z]+"
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "[a-z]+", doc.Find(`input[type="text"]`).AttrOr("pattern", ""))
	})

	t.Run("min_max_step", func(t *testing.T) {
		f := field("qty", "text")
		f.Min = "1"
		f.Max = "10"
		f.Step = "2"
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "1", doc.Find(`input[type="text"]`).AttrOr("min", ""))
		assert.Equal(t, "10", doc.Find(`input[type="text"]`).AttrOr("max", ""))
		assert.Equal(t, "2", doc.Find(`input[type="text"]`).AttrOr("step", ""))
	})

	t.Run("min_max_step_empty", func(t *testing.T) {
		f := field("qty", "text")
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("min", ""))
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("max", ""))
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("step", ""))
	})

	t.Run("with_help", func(t *testing.T) {
		f := field("username", "text")
		f.HelpText = "Enter your username"
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Enter your username", doc.Find(`p.form-help[id="username-help"]`).Text())
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("username", "text")
		f.Errors = []string{"Required field"}
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="text"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "username-error", doc.Find(`input[type="text"]`).AttrOr("aria-describedby", ""))
		assert.Equal(t, "Required field", doc.Find(`p.form-error[id="username-error"][role="alert"]`).Text())
	})

	t.Run("with_errors_no_errors", func(t *testing.T) {
		f := field("username", "text")
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("aria-invalid", ""))
		assert.Zero(t, doc.Find(".form-error").Length())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("username", "text")
		f.Attrs = nil
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="text"]`).AttrOr("data-custom", ""))
	})

	t.Run("custom_attrs", func(t *testing.T) {
		f := field("username", "text")
		f.Attrs = map[string]any{"data-test": "value", "data-role": "input"}
		html := renderToString(t, TextField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "value", doc.Find(`input[type="text"]`).AttrOr("data-test", ""))
		assert.Equal(t, "input", doc.Find(`input[type="text"]`).AttrOr("data-role", ""))
	})
}

func TestEmailField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("email", "email", "Email")
		f.Value = "a@b.com"
		html := renderToString(t, EmailField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="email"]`).Length())
		assert.Equal(t, "email", doc.Find(`input[type="email"]`).AttrOr("name", ""))
		assert.Equal(t, "a@b.com", doc.Find(`input[type="email"]`).AttrOr("value", ""))
		assert.Equal(t, "Email", doc.Find(`label[for="email"]`).Text())
		assert.NotZero(t, doc.Find(`div.form-field`).Length())
	})

	t.Run("required", func(t *testing.T) {
		f := field("email", "email")
		f.Required = true
		html := renderToString(t, EmailField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="email"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("email", "email")
		f.Placeholder = "you@example.com"
		html := renderToString(t, EmailField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "you@example.com", doc.Find(`input[type="email"]`).AttrOr("placeholder", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("email", "email")
		f.Errors = []string{"Invalid email"}
		html := renderToString(t, EmailField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="email"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Invalid email", doc.Find(`p.form-error[id="email-error"][role="alert"]`).Text())
	})

	t.Run("with_help", func(t *testing.T) {
		f := field("email", "email")
		f.HelpText = "We won't spam you"
		html := renderToString(t, EmailField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "We won't spam you", doc.Find("p.form-help").Text())
	})
}

func TestPasswordField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("password", "password", "Password")
		html := renderToString(t, PasswordField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="password"]`).Length())
		assert.Equal(t, "password", doc.Find(`input[type="password"]`).AttrOr("name", ""))
		assert.Equal(t, "Password", doc.Find(`label[for="password"]`).Text())
		assert.Equal(t, "", doc.Find(`input[type="password"]`).AttrOr("value", ""))
	})

	t.Run("required", func(t *testing.T) {
		f := field("password", "password")
		f.Required = true
		html := renderToString(t, PasswordField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="password"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("password", "password")
		f.Placeholder = "Min 8 characters"
		html := renderToString(t, PasswordField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Min 8 characters", doc.Find(`input[type="password"]`).AttrOr("placeholder", ""))
	})

	t.Run("autocomplete", func(t *testing.T) {
		f := field("password", "password")
		f.Autocomplete = "current-password"
		html := renderToString(t, PasswordField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "current-password", doc.Find(`input[type="password"]`).AttrOr("autocomplete", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("password", "password")
		f.Errors = []string{"Too short"}
		html := renderToString(t, PasswordField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="password"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Too short", doc.Find(`p.form-error[id="password-error"][role="alert"]`).Text())
	})
}

func TestNumberField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("age", "number", "Age")
		f.Value = "25"
		html := renderToString(t, NumberField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="number"]`).Length())
		assert.Equal(t, "age", doc.Find(`input[type="number"]`).AttrOr("name", ""))
		assert.Equal(t, "25", doc.Find(`input[type="number"]`).AttrOr("value", ""))
		assert.Equal(t, "Age", doc.Find(`label[for="age"]`).Text())
	})

	t.Run("min_max_step", func(t *testing.T) {
		f := field("age", "number")
		f.Min = "18"
		f.Max = "120"
		f.Step = "1"
		html := renderToString(t, NumberField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "18", doc.Find(`input[type="number"]`).AttrOr("min", ""))
		assert.Equal(t, "120", doc.Find(`input[type="number"]`).AttrOr("max", ""))
		assert.Equal(t, "1", doc.Find(`input[type="number"]`).AttrOr("step", ""))
	})

	t.Run("required", func(t *testing.T) {
		f := field("age", "number")
		f.Required = true
		html := renderToString(t, NumberField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="number"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("age", "number")
		f.Placeholder = "Your age"
		html := renderToString(t, NumberField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Your age", doc.Find(`input[type="number"]`).AttrOr("placeholder", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("age", "number")
		f.Errors = []string{"Must be at least 18"}
		html := renderToString(t, NumberField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="number"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Must be at least 18", doc.Find(`p.form-error[id="age-error"][role="alert"]`).Text())
	})
}

func TestDateField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("dob", "date", "Date of Birth")
		f.Value = "2024-01-15"
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="date"]`).Length())
		assert.Equal(t, "dob", doc.Find(`input[type="date"]`).AttrOr("name", ""))
		assert.Equal(t, "2024-01-15", doc.Find(`input[type="date"]`).AttrOr("value", ""))
		assert.Equal(t, "Date of Birth", doc.Find(`label[for="dob"]`).Text())
	})

	t.Run("min_max", func(t *testing.T) {
		f := field("dob", "date")
		f.Min = "1900-01-01"
		f.Max = "2024-12-31"
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "1900-01-01", doc.Find(`input[type="date"]`).AttrOr("min", ""))
		assert.Equal(t, "2024-12-31", doc.Find(`input[type="date"]`).AttrOr("max", ""))
	})

	t.Run("required", func(t *testing.T) {
		f := field("dob", "date")
		f.Required = true
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="date"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("no_placeholder_autocomplete", func(t *testing.T) {
		f := field("dob", "date")
		f.Placeholder = "ignored"
		f.Autocomplete = "ignored"
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="date"]`).AttrOr("placeholder", ""))
		assert.Equal(t, "", doc.Find(`input[type="date"]`).AttrOr("autocomplete", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("dob", "date")
		f.Errors = []string{"Invalid date"}
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="date"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Invalid date", doc.Find(`p.form-error[id="dob-error"][role="alert"]`).Text())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("dob", "date")
		f.Attrs = nil
		html := renderToString(t, DateField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find("div.form-field").AttrOr("data-custom", ""))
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
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`select[name="country"]`).Length())
		assert.Equal(t, "Country", doc.Find(`label[for="country"]`).Text())
		assert.Equal(t, "United States", doc.Find(`option[value="us"]`).Text())
		assert.Equal(t, "United Kingdom", doc.Find(`option[value="uk"]`).Text())
	})

	t.Run("selected", func(t *testing.T) {
		f := field("country", "select")
		f.Value = "uk"
		f.Options = []formwerk.Option{
			{Value: "us", Label: "United States"},
			{Value: "uk", Label: "United Kingdom"},
		}
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		_, selected := doc.Find(`option[value="us"]`).Attr("selected")
		assert.False(t, selected)
		_, selected = doc.Find(`option[value="uk"]`).Attr("selected")
		assert.True(t, selected)
	})

	t.Run("required", func(t *testing.T) {
		f := field("country", "select")
		f.Required = true
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`select[name="country"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("multiple", func(t *testing.T) {
		f := field("country", "select")
		f.Multiple = true
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`select[name="country"]`).Attr("multiple")
		assert.True(t, ok)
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
		doc := htmlDoc(t, html)
		_, selected := doc.Find(`option[value="red"]`).Attr("selected")
		assert.True(t, selected)
		_, selected = doc.Find(`option[value="blue"]`).Attr("selected")
		assert.True(t, selected)
		_, selected = doc.Find(`option[value="green"]`).Attr("selected")
		assert.False(t, selected)
	})

	t.Run("multiple_false", func(t *testing.T) {
		f := field("country", "select")
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`select[name="country"]`).AttrOr("multiple", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("country", "select")
		f.Errors = []string{"Please select a country"}
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`select[name="country"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Please select a country", doc.Find(`p.form-error[id="country-error"][role="alert"]`).Text())
	})

	t.Run("empty_options", func(t *testing.T) {
		f := field("country", "select")
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`select[name="country"]`).Length())
		assert.Zero(t, doc.Find("option").Length())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("country", "select")
		f.Attrs = nil
		html := renderToString(t, SelectField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find("div.form-field").AttrOr("data-custom", ""))
	})
}

func TestTextareaField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("bio", "textarea", "Bio")
		f.Value = "Hello world"
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`textarea[name="bio"]`).Length())
		assert.Equal(t, "Bio", doc.Find(`label[for="bio"]`).Text())
		assert.Equal(t, "Hello world", doc.Find(`textarea[name="bio"]`).Text())
	})

	t.Run("rows", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Rows = 5
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "5", doc.Find(`textarea[name="bio"]`).AttrOr("rows", ""))
	})

	t.Run("rows_zero", func(t *testing.T) {
		f := field("bio", "textarea")
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`textarea[name="bio"]`).AttrOr("rows", ""))
	})

	t.Run("required", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Required = true
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`textarea[name="bio"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("placeholder", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Placeholder = "Tell us about yourself"
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "Tell us about yourself", doc.Find(`textarea[name="bio"]`).AttrOr("placeholder", ""))
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Errors = []string{"Bio is too long"}
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`textarea[name="bio"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Bio is too long", doc.Find(`p.form-error[id="bio-error"][role="alert"]`).Text())
	})

	t.Run("empty_value", func(t *testing.T) {
		f := field("bio", "textarea")
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`textarea[name="bio"]`).Length())
		assert.Equal(t, "", doc.Find(`textarea[name="bio"]`).Text())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("bio", "textarea")
		f.Attrs = nil
		html := renderToString(t, TextareaField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find("div.form-field").AttrOr("data-custom", ""))
	})
}

func TestCheckboxField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("agree", "checkbox", "I agree")
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="checkbox"]`).Length())
		assert.Equal(t, "agree", doc.Find(`input[type="checkbox"]`).AttrOr("name", ""))
		assert.Equal(t, "true", doc.Find(`input[type="checkbox"]`).AttrOr("value", ""))
		assert.Equal(t, "I agree", doc.Find(`label[for="agree"]`).Text())
		assert.NotZero(t, doc.Find(`div.form-field-checkbox`).Length())
	})

	t.Run("checked", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Value = "true"
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="checkbox"]`).Attr("checked")
		assert.True(t, ok)
	})

	t.Run("unchecked", func(t *testing.T) {
		f := field("agree", "checkbox")
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="checkbox"]`).Attr("checked")
		assert.False(t, ok)
	})

	t.Run("required", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Required = true
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="checkbox"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("label_after_input", func(t *testing.T) {
		f := fieldWithLabel("agree", "checkbox", "I agree")
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		inputIdx := strings.Index(html, `<input type="checkbox"`)
		labelIdx := strings.Index(html, `<label for="agree"`)
		assert.True(t, inputIdx < labelIdx, "label should appear after input in checkbox")
		assert.NotZero(t, doc.Find(`input[type="checkbox"] + label`).Length())
	})

	t.Run("checkbox_css_class", func(t *testing.T) {
		f := field("agree", "checkbox")
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(".form-checkbox").Length())
		assert.Zero(t, doc.Find(".form-input").Length())
	})

	t.Run("checkbox_css_with_error", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Errors = []string{"Required"}
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="checkbox"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "Required", doc.Find(`p.form-error[id="agree-error"][role="alert"]`).Text())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("agree", "checkbox")
		f.Attrs = nil
		html := renderToString(t, CheckboxField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find("div.form-field-checkbox").AttrOr("data-custom", ""))
	})
}

func TestFileField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := fieldWithLabel("avatar", "file", "Avatar")
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="file"]`).Length())
		assert.Equal(t, "avatar", doc.Find(`input[type="file"]`).AttrOr("name", ""))
		assert.Equal(t, "Avatar", doc.Find(`label[for="avatar"]`).Text())
	})

	t.Run("accept", func(t *testing.T) {
		f := field("avatar", "file")
		f.Accept = "image/*,.pdf"
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "image/*,.pdf", doc.Find(`input[type="file"]`).AttrOr("accept", ""))
	})

	t.Run("accept_empty", func(t *testing.T) {
		f := field("avatar", "file")
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="file"]`).AttrOr("accept", ""))
	})

	t.Run("multiple", func(t *testing.T) {
		f := field("photos", "file")
		f.Multiple = true
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="file"]`).Attr("multiple")
		assert.True(t, ok)
	})

	t.Run("multiple_false", func(t *testing.T) {
		f := field("photos", "file")
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="file"]`).AttrOr("multiple", ""))
	})

	t.Run("required", func(t *testing.T) {
		f := field("avatar", "file")
		f.Required = true
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		_, ok := doc.Find(`input[type="file"]`).Attr("required")
		assert.True(t, ok)
	})

	t.Run("with_errors", func(t *testing.T) {
		f := field("avatar", "file")
		f.Errors = []string{"File is too large"}
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "true", doc.Find(`input[type="file"]`).AttrOr("aria-invalid", ""))
		assert.Equal(t, "File is too large", doc.Find(`p.form-error[id="avatar-error"][role="alert"]`).Text())
	})

	t.Run("no_value_attribute", func(t *testing.T) {
		f := field("avatar", "file")
		f.Value = "ignored.txt"
		html := renderToString(t, FileField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="file"]`).AttrOr("value", ""))
	})
}

func TestHiddenField(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token123"
		html := renderToString(t, HiddenField(f))
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`input[type="hidden"]`).Length())
		assert.Equal(t, "csrf", doc.Find(`input[type="hidden"]`).AttrOr("name", ""))
		assert.Equal(t, "token123", doc.Find(`input[type="hidden"]`).AttrOr("value", ""))
		assert.Zero(t, doc.Find(".form-field").Length())
		assert.Zero(t, doc.Find("label").Length())
		assert.Zero(t, doc.Find(".form-error").Length())
	})

	t.Run("no_wrapper_no_label", func(t *testing.T) {
		f := fieldWithLabel("csrf", "hidden", "CSRF")
		html := renderToString(t, HiddenField(f))
		doc := htmlDoc(t, html)
		assert.Zero(t, doc.Find(`div.form-field`).Length())
		assert.Zero(t, doc.Find("label").Length())
	})

	t.Run("custom_attrs_nil", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token"
		f.Attrs = nil
		html := renderToString(t, HiddenField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "", doc.Find(`input[type="hidden"]`).AttrOr("data-custom", ""))
	})

	t.Run("custom_attrs", func(t *testing.T) {
		f := field("csrf", "hidden")
		f.Value = "token"
		f.Attrs = map[string]any{"data-request-id": "abc123"}
		html := renderToString(t, HiddenField(f))
		doc := htmlDoc(t, html)
		assert.Equal(t, "abc123", doc.Find(`input[type="hidden"]`).AttrOr("data-request-id", ""))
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
		doc := htmlDoc(t, html)
		assert.NotZero(t, doc.Find(`div.form-errors[role="alert"]`).Length())
		assert.Equal(t, "Something went wrong", doc.Find("li").Text())
	})

	t.Run("multiple_errors", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		_ = fs.SetData(url.Values{"name": {"test"}})
		fs.AddFormError("First error")
		fs.AddFormError("Second error")
		html := renderToString(t, ErrorSummary(fs))
		doc := htmlDoc(t, html)
		items := doc.Find("li")
		assert.Equal(t, 2, items.Length())
		assert.Equal(t, "First error", items.First().Text())
		assert.Equal(t, "Second error", items.Last().Text())
	})

	t.Run("structure", func(t *testing.T) {
		fs := formwerk.NewFieldSet[errorSummaryForm]()
		fs.Add(formwerk.Field{Name: "name", Type: "text"})
		_ = fs.SetData(url.Values{"name": {"test"}})
		fs.AddFormError("An error occurred")
		html := renderToString(t, ErrorSummary(fs))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Find("p").Text(), "Please fix the following errors:")
		assert.NotZero(t, doc.Find("ul").Length())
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
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Contains(t, doc.Find("[style]").AttrOr("style", ""), "background:#fff3cd")
		assert.Contains(t, doc.Find("[style]").AttrOr("style", ""), "border:2px dashed #dc3545")
		assert.Zero(t, doc.Find("input").Length())
		assert.Zero(t, doc.Find("label").Length())
	})

	t.Run("FieldWrapper_valid_field_renders_normally", func(t *testing.T) {
		f := formwerk.Field{Name: "test", Type: "text", Label: "Test"}
		html := renderToString(t, FieldWrapper(f))
		doc := htmlDoc(t, html)
		assert.NotContains(t, doc.Text(), "Invalid form field")
		assert.NotZero(t, doc.Find(`div.form-field`).Length())
	})

	t.Run("TextField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, TextField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="text"]`).Length())
	})

	t.Run("EmailField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, EmailField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="email"]`).Length())
	})

	t.Run("PasswordField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, PasswordField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="password"]`).Length())
	})

	t.Run("NumberField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, NumberField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="number"]`).Length())
	})

	t.Run("DateField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, DateField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="date"]`).Length())
	})

	t.Run("SelectField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, SelectField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find("select").Length())
	})

	t.Run("TextareaField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, TextareaField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find("textarea").Length())
	})

	t.Run("CheckboxField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, CheckboxField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="checkbox"]`).Length())
	})

	t.Run("FileField_renders_error_block", func(t *testing.T) {
		html := renderToString(t, FileField(invalid))
		doc := htmlDoc(t, html)
		assert.Contains(t, doc.Text(), "Invalid form field")
		assert.Zero(t, doc.Find(`input[type="file"]`).Length())
	})

	t.Run("HiddenField_renders_nothing", func(t *testing.T) {
		html := renderToString(t, HiddenField(invalid))
		assert.Empty(t, html)
	})
}
