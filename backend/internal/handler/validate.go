package handler

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var (
	// validate is safe for concurrent use and caches the struct metadata.
	validate = newValidator()
)

// Validate checks the `validate` tags of v. It returns an error wrapping
// [ErrInvalidBody] naming the first field that fails, by its JSON name.
func Validate(v any) error {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}

	var failures validator.ValidationErrors
	if errors.As(err, &failures) && len(failures) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalidBody, describe(failures[0]))
	}

	return fmt.Errorf("%w: %w", ErrInvalidBody, err)
}

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}

		return name
	})

	return v
}

// describe words a failure as "hops[0].quantity_g must be greater than 0".
func describe(failure validator.FieldError) string {
	_, path, _ := strings.Cut(failure.Namespace(), ".")
	if path == "" {
		path = failure.Field()
	}

	param := failure.Param()

	switch failure.Tag() {
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", path, param)
	case "gte":
		return fmt.Sprintf("%s must be at least %s", path, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", path, param)
	case "lte":
		return fmt.Sprintf("%s must be at most %s", path, param)
	case "min":
		return fmt.Sprintf("%s must have at least %s items", path, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", path, strings.ReplaceAll(param, " ", ", "))
	default:
		return fmt.Sprintf("%s is invalid (%s)", path, failure.Tag())
	}
}
