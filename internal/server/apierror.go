package server

import "net/http"

const (
	codeUnauthorized     = "unauthorized"
	codeEditsDisabled    = "edits_disabled"
	codeInvalidJSON      = "invalid_json"
	codeRequestTooLarge  = "request_too_large"
	codeValidationFailed = "validation_failed"
	codeNotFound         = "not_found"
	codeInternal         = "internal_error"
)

type apiErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, apiErrorBody{Error: message, Code: code})
}
