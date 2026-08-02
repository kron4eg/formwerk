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

## Type-safe field access

`FieldSet[T].FieldFor` retrieves a `Field` by pointer to a struct member — no string literals, compiler‑verified:

```go
fs, _ := formwerk.FieldSetFrom[LoginForm](r.PostForm)

emailField := fs.FieldFor(&fs.Form.Email)
nameField  := fs.FieldFor(&fs.Form.Name)

if emailField.IsValid() {
    fmt.Println(emailField.Value)
}
```

When the pointer cannot be resolved (e.g. you pass a `form:"-"` field, a nil pointer, or a pointer that does not belong to the form struct) the returned `Field` is the sentinel `formwerk.InvalidField` and `IsValid()` returns `false`.

### In templ templates

```templ
templ LoginPage(fs *formwerk.FieldSet[LoginForm]) {
    @formfields.ErrorSummary(fs)
    <form method="post" enctype={ fs.Encoding() }>
        @formfields.EmailField(fs.FieldFor(&fs.Form.Email))
        @formfields.PasswordField(fs.FieldFor(&fs.Form.Password))
        <button type="submit">Login</button>
    </form>
}
```

No `switch f.Name` or magic strings — the compiler ensures the field exists.

## File uploads

Adding a file field automatically sets `fs.Encoding()` to `"multipart/form-data"`. Use `ParseMultipartForm` on the request
and call `SetMultipartData` to decode regular form values, populate file headers, and copy uploaded filenames into the
decoded struct (string fields for a single file, `[]string` for multiple).

### Single file

```go
type UploadForm struct {
	Name   string `form:"name"   field:"type=text,label=Name"     validate:"required"`
	Avatar string `form:"avatar" field:"type=file,accept=.png,.jpg" validate:"required"`
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fs := formwerk.NewFieldSet[UploadForm]()
	fs.Add(formwerk.Field{Name: "name", Type: "text"})
	fs.Add(formwerk.Field{Name: "avatar", Type: "file", Accept: ".png,.jpg"})

	err := fs.SetMultipartData(r.MultipartForm)
	if err != nil {
		fmt.Fprintf(w, "error: %v", err)
		return
	}

	if fs.Valid() {
		// fs.Form.Name = "John"
		// fs.Form.Avatar = "photo.jpg"
		// avatarField, _ := fs.Field("avatar")
		// avatarField.FileHeaders[0].Open() to read the file
		fmt.Fprintf(w, "Uploaded: %s (%s)", fs.Form.Avatar, fs.Form.Name)
		return
	}

	// render form with errors
	for _, field := range fs.Fields() {
		fmt.Fprintf(w, "%s: %v\n", field.Name, field.Errors)
	}
}
```

### Multiple files

```go
type GalleryForm struct {
	Title string   `form:"title"  field:"type=text,label=Title"    validate:"required"`
	Files []string `form:"photos" field:"type=file,multiple,accept=image/*"`
}

func galleryHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil { // 32 MB
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fs := formwerk.NewFieldSet[GalleryForm]()
	fs.Add(formwerk.Field{Name: "title", Type: "text"})
	fs.Add(formwerk.Field{Name: "photos", Type: "file", Multiple: true, Accept: "image/*"})

	err := fs.SetMultipartData(r.MultipartForm)
	if err != nil {
		fmt.Fprintf(w, "error: %v", err)
		return
	}

	if fs.Valid() {
		// fs.Form.Title = "Vacation"
		// fs.Form.Files = []string{"img1.jpg", "img2.jpg"}
		fmt.Fprintf(w, "Uploaded %d files", len(fs.Form.Files))
		return
	}

	for _, field := range fs.Fields() {
		fmt.Fprintf(w, "%s: %v\n", field.Name, field.Errors)
	}
}
```

### Template

File fields strip the `value` attribute and use `encoding="{{.Encoding}}"`:

```html
<form method="post" enctype="{{.Encoding}}">
  {{range .Fields}}
    <label>{{.Label}}</label>
    {{if eq .Type "file"}}
      <input type="file" name="{{.Name}}" accept="{{.Accept}}" {{if .Multiple}}multiple{{end}} {{if .Required}}required{{end}} />
    {{else}}
      <input type="{{.Type}}" name="{{.Name}}" value="{{.Value}}" />
    {{end}}
    {{if .HasErrors}}
      <ul>{{range .Errors}}<li>{{.}}</li>{{end}}</ul>
    {{end}}
  {{end}}
  <button type="submit">Submit</button>
</form>
```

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

## formfields — templ-based rendering

The submodule `github.com/kron4eg/formwerk/formfields` provides [templ](https://github.com/a-h/templ)-based HTML
components for rendering forms built with `FieldSet[T]`. It includes typed field templates (text, email, password,
number, date, select, textarea, checkbox, file, hidden) and an `ErrorSummary` component — all with built-in ARIA
attributes and error styling.

```bash
go get github.com/kron4eg/formwerk/formfields@latest
```

### Dependencies

| Dependency | Purpose |
|------------|---------|
| [github.com/a-h/templ](https://github.com/a-h/templ) | Template engine for type-safe HTML rendering |
| [github.com/kron4eg/formwerk](https://github.com/kron4eg/formwerk) | Core form management (via `replace` directive) |
| [github.com/stretchr/testify](https://github.com/stretchr/testify) | Test assertions |

### Usage

```templ
package pages

import (
	"github.com/kron4eg/formwerk"
	"github.com/kron4eg/formwerk/formfields"
)

templ LoginPage(fs *formwerk.FieldSet[LoginForm]) {
	<html>
		<body>
			@formfields.ErrorSummary(fs)
			<form method="post" enctype={ fs.Encoding() }>
				@formfields.EmailField(fs.FieldFor(&fs.Form.Email))
				@formfields.PasswordField(fs.FieldFor(&fs.Form.Password))
				@formfields.SelectField(fs.FieldFor(&fs.Form.Country))
				<button type="submit">Login</button>
			</form>
		</body>
	</html>
}
```

`FieldFor` lets you reference form fields by pointer (`&fs.Form.Email` instead of the string `"email"`), so the compiler catches typos and renames.

## Shoulders of Giants

`form` and `validation` tags are handled by the excellent libraries:

- [github.com/go-playground/form/v4](https://pkg.go.dev/github.com/go-playground/form/v4)
- [github.com/go-playground/validator/v10](https://pkg.go.dev/github.com/go-playground/validator/v10)
