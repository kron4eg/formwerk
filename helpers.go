package formwerk

import (
	"net/url"

	"github.com/go-playground/form/v4"
	"github.com/go-playground/validator/v10"
)

func Validate(val any) error {
	validate := validator.New()

	return validate.Struct(val)
}

func Decode[T any](values url.Values) (T, error) {
	var val T
	decoder := form.NewDecoder()

	return val, decoder.Decode(&val, values)
}
