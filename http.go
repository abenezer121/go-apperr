package go_apperr

import (
	"encoding/json"
	"errors"
	"net/http"
)

var httpStatusOverrides = make(map[Code]int)

func RegisterHTTPStatus(code Code, status int) {
	httpStatusOverrides[code] = status
}

func HTTPStatus(code Code) int {
	if s, ok := httpStatusOverrides[code]; ok {
		return s
	}
	switch code {
	case CodeNotFound:
		return http.StatusNotFound
	case CodeAlreadyExists, CodeConflict:
		return http.StatusConflict
	case CodeInvalidInput:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeRateLimited:
		return http.StatusTooManyRequests
	case CodeUnavailable:
		return http.StatusServiceUnavailable
	case CodeTimeout:
		return http.StatusGatewayTimeout
	case CodeFailedDependency:
		return http.StatusFailedDependency
	default:
		return http.StatusInternalServerError
	}
}

type ErrorResponse struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

func WriteHTTP(w http.ResponseWriter, err error, requestID string) {
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	var appErr *Error
	if !errors.As(err, &appErr) {
		// Unknown error — wrap as internal, never expose the original
		appErr = Internal(err, "internal error")
	}

	resp := ErrorResponse{
		Code:      string(appErr.Code),
		Message:   appErr.Message,
		RequestID: requestID,
	}

	var valErr *ValidationError
	if errors.As(err, &valErr) {
		resp.Fields = make(map[string]string, len(valErr.Errors))
		for _, fe := range valErr.Errors {
			resp.Fields[fe.Field] = fe.Message
		}
		
		if appErr.Code == CodeInternal {
			resp.Code = string(CodeInvalidInput)
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(HTTPStatus(appErr.Code))
	_ = json.NewEncoder(w).Encode(map[string]any{"error": resp})
}
