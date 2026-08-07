package formwerk

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type fieldTagSetter func(fs *Field, val string)

var fieldTagSetters = map[string]fieldTagSetter{
	"type":         func(fs *Field, val string) { fs.Type = val },
	"label":        func(fs *Field, val string) { fs.Label = val },
	"placeholder":  func(fs *Field, val string) { fs.Placeholder = val },
	"help":         func(fs *Field, val string) { fs.HelpText = val },
	"autocomplete": func(fs *Field, val string) { fs.Autocomplete = val },
	"options":      func(fs *Field, val string) { fs.Options = parseOptions(val) },
	"rows": func(fs *Field, val string) {
		n, _ := fmt.Sscanf(val, "%d", &fs.Rows)
		if n != 1 {
			fs.Rows = 0
		}
	},
	"accept":   func(fs *Field, val string) { fs.Accept = val },
	"min":      func(fs *Field, val string) { fs.Min = val },
	"max":      func(fs *Field, val string) { fs.Max = val },
	"step":     func(fs *Field, val string) { fs.Step = val },
	"pattern":  func(fs *Field, val string) { fs.Pattern = val },
	"multiple": func(fs *Field, val string) { fs.Multiple = val != "false" },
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

// MapValidationErrors maps go-playground/validator errors onto the
// corresponding fields in the FieldSet. It returns true if any errors
// were mapped.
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

	meta := getOrBuildStructMeta(rt)
	if meta == nil {
		return false
	}

	fieldMap := meta.structToForm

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
