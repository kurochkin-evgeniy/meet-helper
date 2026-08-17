// internal/adapters/http/response.go
package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"meet-helper/internal/domain"
)

type ctxKey int

const ctxUserIDKey ctxKey = iota

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON[T any](r *http.Request) (T, error) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	return v, err
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "forbidden"
	case errors.Is(err, domain.ErrInvalidArgument), errors.Is(err, domain.ErrFileNotFound), errors.Is(err, domain.ErrUnsupportedFormat):
		return http.StatusBadRequest, "invalid_argument"
	case errors.Is(err, domain.ErrCannotRetry):
		return http.StatusConflict, "cannot_retry"
	case errors.Is(err, domain.ErrUserAlreadyExists):
		return http.StatusConflict, "user_already_exists"
	case errors.Is(err, domain.ErrExternalUnavailable):
		return http.StatusServiceUnavailable, "external_unavailable"
	case errors.Is(err, domain.ErrExternalTimeout):
		return http.StatusGatewayTimeout, "external_timeout"
	default:
		return http.StatusInternalServerError, "internal"
	}
}

func UserIDFromContext(ctx context.Context) int64 {
	if id, ok := ctx.Value(ctxUserIDKey).(int64); ok {
		return id
	}
	return 0
}
