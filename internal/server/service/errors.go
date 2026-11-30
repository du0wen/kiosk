package service

import "net/http"

type Error struct {
	Status  int
	Code    string
	Message string
	Quota   string
	Current int64
	Limit   int64
}

func (e *Error) Error() string { return e.Message }

func BadRequest(msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: msg}
}

func Unauthorized(msg string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: msg}
}

func Forbidden(msg string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "forbidden", Message: msg}
}

func InsufficientScope(scope string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "insufficient_scope", Message: "Token does not grant required scope " + scope}
}

func NotFound(msg string) *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: msg}
}

func Conflict(code, msg string) *Error {
	return &Error{Status: http.StatusConflict, Code: code, Message: msg}
}

func QuotaExceeded(quota string, current, limit int64) *Error {
	return &Error{
		Status:  http.StatusConflict,
		Code:    "quota_exceeded",
		Message: "Organization quota exceeded for " + quota,
		Quota:   quota,
		Current: current,
		Limit:   limit,
	}
}

func TooLarge(msg string) *Error {
	return &Error{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: msg}
}

func RateLimited() *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "Rate limit exceeded"}
}

func Unavailable(code, msg string) *Error {
	return &Error{Status: http.StatusServiceUnavailable, Code: code, Message: msg}
}

func Internal(msg string) *Error {
	return &Error{Status: http.StatusInternalServerError, Code: "internal", Message: msg}
}
