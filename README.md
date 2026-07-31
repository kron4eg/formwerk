# formwerk

Server-side HTML form management for Go. Build field definitions from struct tags, decode `url.Values`, run validation,
and collect errors — all in one call.

## Install

```bash
go get github.com/kron4eg/formwerk@latest
```

## Quick start

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/kron4eg/formwerk"
)

type LoginForm struct {
	Email    string `form:"email"    field:"type=email,label=Email Address"  validate:"required,email"`
	Password string `form:"password" field:"type=password,label=Password"    validate:"required,min=8"`
}

// TODO: somehow handle CSRF outside
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	fs, err := formwerk.FieldSetFrom[LoginForm](r.PostForm)
	if err != nil {
		fmt.Fprintf(w, "error: %v", err)
		return
	}

	if fs.Valid() {
		// use the decoded struct (see note below)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	// render the form with errors
	for _, field := range fs.Fields() {
		fmt.Fprintf(w, "%s: %v\n", field.Name, field.Errors)
	}
}
```

### Template usage

Since `FieldSet[T]` holds populated `Field` values, you can pass it directly to templates:

```html
<form method="post" enctype="{{.Encoding}}">
  {{range .Fields}}
    <label>{{.Label}}</label>
    <input type="{{.Type}}" name="{{.Name}}" value="{{.Value}}" />
    {{if .HasErrors}}
      <ul>{{range .Errors}}<li>{{.}}</li>{{end}}</ul>
    {{end}}
  {{end}}
  <button type="submit">Submit</button>
</form>
```

## Struct tags

Three struct tags drive form behaviour:

### `form` — field name

Maps a struct field to a form field name. Use `"-"` to skip a field. Required for a field to appear in the resulting `FieldSet`.

```go
Name string `form:"username"`
```

### `field` — rendering hints

Comma-separated `key=value` pairs that control HTML rendering. Boolean flags (like `multiple`) need no value.

| Key | Example | Effect |
|-----|---------|--------|
| `type` | `type=email` | HTML input type (default: `"text"`) |
| `label` | `label=Email Address` | Human-readable label |
| `placeholder` | `placeholder=you@example.com` | Placeholder text |
| `help` | `help=We never share your email` | Help/description text |
| `autocomplete` | `autocomplete=on` | Autocomplete attribute |
| `options` | `options=us:United States\|de:Germany` | Pipe-separated `value:label` pairs |
| `rows` | `rows=5` | Textarea rows |
| `accept` | `accept=.png,.jpg` | File input accept |
| `min` | `min=0` | Number/range minimum |
| `max` | `max=100` | Number/range maximum |
| `step` | `step=1` | Number/range step |
| `pattern` | `pattern=[A-Z]+` | Validation pattern |
| `multiple` | `multiple` | Multi-value flag |

### `validate` — validation rules

Standard `go-playground/validator` rules. See [the validator docs](https://pkg.go.dev/github.com/go-playground/validator/v10) for the full set.

```go
Email string `validate:"required,email"`
Age   int    `validate:"required,min=18,max=120"`
```

### Putting them together

```go
type SignupForm struct {
	Name     string `form:"name"     field:"type=text,label=Full Name"       validate:"required,min=2"`
	Email    string `form:"email"    field:"type=email,label=Email Address"  validate:"required,email"`
	Country  string `form:"country"  field:"type=select,label=Country,options=us:United States|de:Germany|jp:Japan" validate:"required"`
	Password string `form:"password" field:"type=password,label=Password"    validate:"required,min=8"`
	Bio      string `form:"bio"      field:"type=textarea,label=Bio,rows=5"`
	Internal string `form:"-"`  // skipped
}
```

## Validation error messages

When validation fails, errors are mapped to individual fields with human-readable messages:

| Validator tag | Message |
|---------------|---------|
| `required` | `This field is required` |
| `min` | `Must be at least N characters` |
| `max` | `Must be at most N characters` |
| `len` | `Must be exactly N characters` |
| `email` | `Must be a valid email address` |
| `url` | `Must be a valid URL` |
| `eqfield` | `Must match fieldname` |
| other | `Failed validation: tagname` |

## File uploads

Adding a field with `Type == "file"` automatically sets the form encoding to `multipart/form-data`.

```go
type UploadForm struct {
	Avatar string `form:"avatar" field:"type=file,accept=.png,.jpg" validate:"required"`
	Resume string `form:"resume" field:"type=file,accept=.pdf"`
}
```

Check `fs.Encoding()` in your template to set the correct `enctype`.

## Low-level API

If you need manual control, use `NewFieldSet[T]()` and call methods directly:

```go
func process(w http.ResponseWriter, r *http.Request) {
	fs := formwerk.NewFieldSet[LoginForm]()

	fs.Add(formwerk.Field{
		Name:     "email",
		Type:     "email",
		Label:    "Email Address",
		Required: true,
	})

	fs.Add(formwerk.Field{
		Name:     "password",
		Type:     "password",
		Label:    "Password",
		Required: true,
	})

	// populate values from request
	if r.FormValue("email") != "" {
		_ = fs.SetData(r.PostForm)
	}

	if fs.Valid() {
		fmt.Fprint(w, "ok")
		return
	}

	// render with errors
}
```

## Shoulders of Giants

`form` and `validation` tags are handler by the excelent libraries:

- github.com/go-playground/form/v4
- github.com/go-playground/validator/v10
