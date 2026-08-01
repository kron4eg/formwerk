package formwerk

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func FieldSetFrom[T any](vals ...url.Values) (*FieldSet[T], error) {
	var t T
	fs := NewFieldSet[T]()

	rt := reflectStructType(t)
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

	if len(vals) > 0 {
		if err := fs.SetData(vals[0]); err != nil {
			return nil, err
		}
	}

	return fs, nil
}

func reflectStructType(t any) reflect.Type {
	rt := reflect.TypeOf(t)
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct {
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

type fieldTagSetter func(fs *Field, val string)

var fieldTagSetters = map[string]fieldTagSetter{
	"type":         func(fs *Field, val string) { fs.Type = val },
	"label":        func(fs *Field, val string) { fs.Label = val },
	"placeholder":  func(fs *Field, val string) { fs.Placeholder = val },
	"help":         func(fs *Field, val string) { fs.HelpText = val },
	"autocomplete": func(fs *Field, val string) { fs.Autocomplete = val },
	"options":      func(fs *Field, val string) { fs.Options = parseOptions(val) },
	"rows":         func(fs *Field, val string) { fmt.Sscanf(val, "%d", &fs.Rows) },
	"accept":       func(fs *Field, val string) { fs.Accept = val },
	"min":          func(fs *Field, val string) { fs.Min = val },
	"max":          func(fs *Field, val string) { fs.Max = val },
	"step":         func(fs *Field, val string) { fs.Step = val },
	"pattern":      func(fs *Field, val string) { fs.Pattern = val },
	"multiple":     func(fs *Field, val string) { fs.Multiple = true },
}

func applyFieldTag(fs *Field, tag string) {
	if tag == "" {
		return
	}
	for entry := range strings.SplitSeq(tag, ",") {
		key, val := splitKV(entry)
		if set, ok := fieldTagSetters[key]; ok {
			set(fs, val)
		}
	}
}

func MapValidationErrors[T any](fieldset *FieldSet[T], data any, err error) bool {
	if err == nil {
		return false
	}

	validationErrors, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		return false
	}

	rt := reflect.TypeOf(data)
	if rt == nil {
		return false
	}
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}

	fieldMap := make(map[string]string)
	for f := range rt.Fields() {
		if formTag := f.Tag.Get("form"); formTag != "" && formTag != "-" {
			fieldMap[f.Name] = formTag
		}
	}

	mapped := false
	for _, ve := range validationErrors {
		formName, ok := fieldMap[ve.Field()]
		if !ok {
			continue
		}

		fieldset.AddFieldError(formName, validationMessage(ve))
		mapped = true
	}
	return mapped
}

func splitKV(s string) (key, val string) {
	s = strings.TrimSpace(s)
	before, after, ok := strings.Cut(s, "=")
	if !ok {
		return s, ""
	}
	return strings.TrimSpace(before), strings.TrimSpace(after)
}

const optionKVCount = 2

func parseOptions(s string) []Option {
	var opts []Option
	for pair := range strings.SplitSeq(s, "|") {
		parts := strings.SplitN(pair, ":", optionKVCount)
		if len(parts) == optionKVCount {
			opts = append(opts, Option{Value: strings.TrimSpace(parts[0]), Label: strings.TrimSpace(parts[1])})
		}
	}
	return opts
}

func tagHasKeyword(tag, keyword string) bool {
	for _, part := range strings.Split(tag, ",") {
		if strings.TrimSpace(part) == keyword {
			return true
		}
	}
	return false
}

func validationMessage(ve validator.FieldError) string {
	switch ve.Tag() {
	case "required":
		return "This field is required"
	case "min":
		return fmt.Sprintf("Must be at least %s", ve.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s", ve.Param())
	case "email":
		return "Must be a valid email address"
	case "url":
		return "Must be a valid URL"
	case "len":
		return fmt.Sprintf("Must be exactly %s characters", ve.Param())
	case "eqfield":
		return fmt.Sprintf("Must match %s", ve.Param())
	default:
		return fmt.Sprintf("Failed validation: %s", ve.Tag())
	}
}
