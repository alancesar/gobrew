// Package handler implements the HTTP handlers of the gobrew API.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// maxBodyBytes caps request bodies to protect the server from oversized
// payloads.
const maxBodyBytes = 1 << 20 // 1 MiB

// errorResponse is the JSON body returned on 4xx and 5xx responses.
type errorResponse struct {
	Error string `json:"error"`
	// Details lists the failed validation rules, as "field: rule".
	Details []string `json:"details,omitempty"`
}

// newValidator returns a validator that reports fields by their JSON name
// (e.g. "hops[0].alpha_acids") instead of the Go field name.
func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}

		return name
	})

	return v
}

// decodeAndValidate decodes the JSON request body into dst and validates it.
// On failure it writes a 400 response and returns false.
func decodeAndValidate(w http.ResponseWriter, r *http.Request, v *validator.Validate, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeJSON(w, r, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})

		return false
	}

	if err := v.Struct(dst); err != nil {
		writeJSON(w, r, http.StatusBadRequest, errorResponse{
			Error:   "invalid request",
			Details: validationDetails(err),
		})

		return false
	}

	return true
}

// validationDetails turns validator errors into "field: rule" messages,
// e.g. "hops[0].form: oneof=pellet whole".
func validationDetails(err error) []string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return []string{err.Error()}
	}

	details := make([]string, 0, len(validationErrors))
	for _, fe := range validationErrors {
		// Drop the root struct name: "CalculateBitternessRequest.hops[0].form".
		_, field, _ := strings.Cut(fe.Namespace(), ".")

		rule := fe.Tag()
		if fe.Param() != "" {
			rule = fmt.Sprintf("%s=%s", rule, fe.Param())
		}

		details = append(details, fmt.Sprintf("%s: %s", field, rule))
	}

	return details
}

// writeJSON writes body as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		// Headers are already sent; the client most likely went away.
		slog.ErrorContext(r.Context(), "writing response", slog.Any("error", err))
	}
}
