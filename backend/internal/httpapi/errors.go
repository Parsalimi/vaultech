package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const MaxRequestBodyBytes int64 = 1 << 20

var (
	ErrBadRequest       = APIError{Status: http.StatusBadRequest, Code: "bad_request", Message: "request is invalid"}
	ErrMethodNotAllowed = APIError{Status: http.StatusMethodNotAllowed, Code: "method_not_allowed", Message: "method is not allowed"}
	ErrUnauthorized     = APIError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "authentication is required"}
	ErrForbidden        = APIError{Status: http.StatusForbidden, Code: "forbidden", Message: "you do not have permission to perform this action"}
	ErrNotFound         = APIError{Status: http.StatusNotFound, Code: "not_found", Message: "resource was not found"}
	ErrConflict         = APIError{Status: http.StatusConflict, Code: "conflict", Message: "request conflicts with existing data"}
	ErrUnprocessable    = APIError{Status: http.StatusUnprocessableEntity, Code: "unprocessable_entity", Message: "request cannot be processed"}
	ErrRateLimited      = APIError{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "too many requests"}
	ErrInternal         = APIError{Status: http.StatusInternalServerError, Code: "internal_error", Message: "internal server error"}
)

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e APIError) Error() string { return e.Code }

type errorBody struct {
	Error errorValue `json:"error"`
}

type errorValue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, err error) {
	apiErr := ErrInternal
	var candidate APIError
	if errors.As(err, &candidate) {
		apiErr = candidate
	}
	WriteJSON(w, apiErr.Status, errorBody{Error: errorValue{Code: apiErr.Code, Message: apiErr.Message}})
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return ErrBadRequest
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return ErrBadRequest
	}
	return nil
}

func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, ErrMethodNotAllowed)
}
