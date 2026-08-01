package formwerk

import (
	"net/url"

	"github.com/go-playground/form/v4"
	"github.com/go-playground/validator/v10"
)

var (
	vld  = validator.New(validator.WithRequiredStructEnabled())
	decd = form.NewDecoder()
)

func Validate(val any) error {
	return vld.Struct(val)
}

func Decode[T any](values url.Values) (T, error) {
	var val T
	return val, decd.Decode(&val, values)
}
