// Package validation decodes JSON request bodies and validates them, turning
// failures into structured *errs.HTTPError values with field-level detail.
package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/egbertp/go-app-boilerplate/internal/errs"
)

// Validatable is implemented by request types that want custom validation
// beyond struct tags. Implement it on a pointer receiver.
type Validatable interface {
	Validate() error
}

// validate is the shared struct-tag validator. It is safe for concurrent use.
var validate = validator.New(validator.WithRequiredStructEnabled())

// Struct validates s against its `validate:"..."` struct tags. Request types
// typically call this from their Validate method.
func Struct(s any) error {
	return validate.Struct(s)
}

// DecodeAndValidate decodes the JSON request body into dst (when a body is
// present) and runs validation if dst implements Validatable. dst must be a
// non-nil pointer. Any failure is returned as a 400 *errs.HTTPError.
func DecodeAndValidate(r *http.Request, dst any) error {
	if r.Body != nil && r.ContentLength != 0 {
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(dst); err != nil && !errors.Is(err, io.EOF) {
			return errs.NewBadRequestError("invalid request body: "+err.Error(), false, nil, nil, nil)
		}
	}

	if v, ok := dst.(Validatable); ok {
		if err := v.Validate(); err != nil {
			msg, fieldErrors := extractValidationErrors(err)
			if len(fieldErrors) > 0 {
				return errs.NewBadRequestError(msg, true, nil, fieldErrors, nil)
			}
			return errs.NewBadRequestError(err.Error(), false, nil, nil, nil)
		}
	}

	return nil
}

// extractValidationErrors converts a validator error into field-level errors.
// It never panics: anything that isn't a validator.ValidationErrors is
// returned with an empty field list so the caller can fall back to the raw
// error message.
func extractValidationErrors(err error) (string, []errs.FieldError) {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err.Error(), nil
	}

	fieldErrors := make([]errs.FieldError, 0, len(validationErrors))
	for _, fe := range validationErrors {
		field := strings.ToLower(fe.Field())
		fieldErrors = append(fieldErrors, errs.FieldError{
			Field: field,
			Error: messageForTag(fe),
		})
	}
	return "Validation failed", fieldErrors
}

func messageForTag(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		if fe.Type().Kind() == reflect.String {
			return fmt.Sprintf("must be at least %s characters", fe.Param())
		}
		return fmt.Sprintf("must be at least %s", fe.Param())
	case "max":
		if fe.Type().Kind() == reflect.String {
			return fmt.Sprintf("must not exceed %s characters", fe.Param())
		}
		return fmt.Sprintf("must not exceed %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "email":
		return "must be a valid email address"
	case "uuid":
		return "must be a valid UUID"
	default:
		if fe.Param() != "" {
			return fmt.Sprintf("failed %s validation (%s)", fe.Tag(), fe.Param())
		}
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func IsValidUUID(s string) bool {
	return uuidRegex.MatchString(s)
}
