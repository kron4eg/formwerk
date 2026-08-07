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

// Validate runs go-playground/validator validation on the given value
// and returns any validation errors.
func Validate(val any) error {
	return vld.Struct(val)
}

// Decode decodes url.Values into a value of type T using go-playground/form.
func Decode[T any](values url.Values) (T, error) {
	var val T
	return val, decd.Decode(&val, values)
}
