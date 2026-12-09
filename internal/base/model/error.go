// Package model 은 여러 패키지가 쓰는 도메인 타입과 오류 코드를 정의한다.
package model

import "errors"

// ErrorCode 는 API 오류 응답의 code 이다.
type ErrorCode string

const (
	CodeLinkNotFound     ErrorCode = "LINK_NOT_FOUND"
	CodeCodeAlreadyUsed  ErrorCode = "CODE_ALREADY_USED"
	CodeInvalidCode      ErrorCode = "INVALID_CODE"
	CodeStoreUnavailable ErrorCode = "STORE_UNAVAILABLE"
	CodeInternal         ErrorCode = "INTERNAL_ERROR"

	CodeBadRequest       ErrorCode = "BAD_REQUEST"
	CodeInvalidTargetURL ErrorCode = "INVALID_TARGET_URL"
	CodeTTLOutOfRange    ErrorCode = "TTL_OUT_OF_RANGE"
	CodeAPIKeyInvalid    ErrorCode = "API_KEY_INVALID"
	CodePermissionDenied ErrorCode = "PERMISSION_DENIED"
	CodeGroupDisabled    ErrorCode = "GROUP_DISABLED"
	CodeDomainNotAllowed ErrorCode = "TARGET_DOMAIN_NOT_ALLOWED"
	CodeLinkExpired      ErrorCode = "LINK_EXPIRED"
	CodeLinkDisabled     ErrorCode = "LINK_DISABLED"
	CodeRateLimited      ErrorCode = "RATE_LIMITED"
	CodeTargetImmutable  ErrorCode = "TARGET_IMMUTABLE"
	CodeLinkPurged       ErrorCode = "LINK_PURGED"

	// 관리 API 에서만 쓴다.
	CodeLoginRequired ErrorCode = "LOGIN_REQUIRED"
	CodeLoginFailed   ErrorCode = "LOGIN_FAILED"
	CodeNotFound      ErrorCode = "NOT_FOUND"
	CodeAlreadyExists ErrorCode = "ALREADY_EXISTS"
)

// Error 는 코드를 가진 오류이다. Message 는 응답에 담을 수 있는 문구이며 원인(cause)은 로그에만 남긴다.
type Error struct {
	Code    ErrorCode
	Message string
	cause   error
}

// NewError 는 오류를 만든다. cause 는 nil 일 수 있다.
func NewError(code ErrorCode, message string, cause error) *Error {
	return &Error{Code: code, Message: message, cause: cause}
}

func (e *Error) Error() string {
	if e.cause != nil {
		return string(e.Code) + ": " + e.Message + ": " + e.cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

// Unwrap 은 원인을 돌려준다.
func (e *Error) Unwrap() error { return e.cause }

// Is 는 코드가 같으면 같은 오류로 본다.
func (e *Error) Is(target error) bool {
	t, ok := errors.AsType[*Error](target)
	return ok && t.Code == e.Code
}

// 비교에 쓰는 오류.
var (
	ErrLinkNotFound    = NewError(CodeLinkNotFound, "link not found", nil)
	ErrCodeAlreadyUsed = NewError(CodeCodeAlreadyUsed, "code is already used", nil)
	ErrInvalidCode     = NewError(CodeInvalidCode, "invalid code", nil)
	ErrNotFound        = NewError(CodeNotFound, "not found", nil)
	ErrAlreadyExists   = NewError(CodeAlreadyExists, "already exists", nil)
)
