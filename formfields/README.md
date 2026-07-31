# formfields

[templ](https://github.com/a-h/templ) components for rendering [formwerk](https://github.com/kron4eg/formwerk) fields as
HTML.

`formwerk` handles struct-tag-driven form definitions, decoding, and validation. `formfields` handles the rendering —
each `formwerk.Field` maps to a corresponding templ component that produces accessible, error-aware HTML.

## Installation

```
go get github.com/kron4eg/formwerk/formfields@latest
```

## Components

All field components accept a `formwerk.Field` and return a `templ.Component`.

### Visible fields

Rendered inside a `<div class="form-field">` wrapper with label, help text, and per-field errors.

| Component | `<input type="...">` | Notes |
|---|---|---|
| `TextField` | `text` | |
| `EmailField` | `email` | |
| `PasswordField` | `password` | |
| `NumberField` | `number` | |
| `DateField` | `date` | |
| `SelectField` | — | Renders `<select>` with `<option>` children from `Field.Options` |
| `TextareaField` | — | Renders `<textarea>`; uses `Field.Rows` if set |
| `CheckboxField` | `checkbox` | Label appears after the input, inside `<div class="form-field-checkbox">` |
| `FileField` | `file` | Supports `Field.Accept` and `Field.Multiple` |

### Hidden fields

| Component | Description |
|---|---|
| `HiddenField` | Bare `<input type="hidden">` — no wrapper, no label, no errors |

### Error summary

| Component | Description |
|---|---|
| `ErrorSummary[T any](fs *formwerk.FieldSet[T])` | Conditionally renders `<div class="form-errors" role="alert">` listing `fs.Errors()` |

## CSS classes

Style these classes in your own stylesheet. The components add no inline styles.

| Class | Applied to |
|---|---|
| `form-field` | Wrapper `<div>` around each visible field |
| `form-field-checkbox` | Inner `<div>` in checkbox fields |
| `form-label` | `<label>` elements |
| `form-input` | `<input>`, `<select>`, `<textarea>` |
| `form-input.error` | Inputs with validation errors |
| `form-checkbox` | Checkbox inputs |
| `form-checkbox.error` | Checkbox inputs with errors |
| `form-help` | Help text `<p>` |
| `form-error` | Per-field error `<p role="alert">` |
| `form-errors` | Error summary `<div role="alert">` |

## Accessibility

- Labels are linked to inputs via `for`/`id` attributes
- Fields with errors set `aria-invalid="true"` and `aria-describedby` pointing to the error `<p>`
- Error blocks use `role="alert"`
- Help text `<p>` has an `id` ending in `-help`

## How it works with formwerk

1. Define a struct with `form`, `field`, and `validate` tags (see [formwerk](https://github.com/kron4eg/formwerk))
2. Call `formwerk.FieldSetFrom[T](r.PostForm)` to build a `FieldSet` populated with the submitted values
3. Use `FieldSet` instance in the templ form that and `@formfields.TextField()` (or any other provided) inside the form.

## License

Apache 2.0
