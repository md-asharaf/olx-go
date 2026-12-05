package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	CodeInvalidId           Code = "INVALID_ID"
	CodeInternalServerError Code = "INTERNAL_SERVER_ERROR"
	CodeValidationFailed    Code = "VALIDATION_FAILED"
	CodeMalformedJson       Code = "MALFORMED_JSON"
)

type error struct {
	Error payload `json:"error"`
}

type payload struct {
	Message string `json:"message"`
	Code    Code   `json:"code"`
	Field   string `json:"field,omitempty"`
}

func Error(w http.ResponseWriter, status int, message string, code Code, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(error{
		Error: payload{
			Message: message,
			Code:    code,
			Field:   field,
		},
	})
}
