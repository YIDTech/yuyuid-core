package response

import (
	"net/http"
	"sync"

	"github.com/YIDTech/yuyuid-core/dictionary"
)

const (
	CodeSuccess                 = "YID-00-001"
	CodeBadRequest              = "YID-01-001"
	CodeUnauthorized            = "YID-02-001"
	CodeTokenExpired            = "YID-02-002"
	CodeForbidden               = "YID-03-001"
	CodeNotFound                = "YID-04-001"
	CodeConflict                = "YID-04-002"
	CodeValidationFailed        = "YID-11-001"
	CodeReady                   = "YID-11-003"
	CodeNotReady                = "YID-11-004"
	CodeTooManyRequests         = "YID-12-001"
	CodeAccountTokenInvalid     = "YID-22-001"
	CodeAccountPasswordRejected = "YID-22-002"
	CodeInternal                = "YID-99-001"
	CodeGeneral                 = "YID-99-002"
)

// CodeMeta describes the default HTTP status and i18n message key for a response code.
type CodeMeta struct {
	Code           string
	DefaultStatus  int
	DefaultMessage string
}

var (
	codeMu       sync.RWMutex
	codeRegistry = map[string]CodeMeta{
		CodeSuccess:                 {Code: CodeSuccess, DefaultStatus: http.StatusOK, DefaultMessage: "general.success"},
		CodeBadRequest:              {Code: CodeBadRequest, DefaultStatus: http.StatusBadRequest, DefaultMessage: "general.validation.failure"},
		CodeUnauthorized:            {Code: CodeUnauthorized, DefaultStatus: http.StatusUnauthorized, DefaultMessage: "auth.credential.invalid"},
		CodeTokenExpired:            {Code: CodeTokenExpired, DefaultStatus: http.StatusUnauthorized, DefaultMessage: "auth.credential.expired"},
		CodeForbidden:               {Code: CodeForbidden, DefaultStatus: http.StatusForbidden, DefaultMessage: "auth.permission.denied"},
		CodeNotFound:                {Code: CodeNotFound, DefaultStatus: http.StatusNotFound, DefaultMessage: "general.data.not.found"},
		CodeConflict:                {Code: CodeConflict, DefaultStatus: http.StatusConflict, DefaultMessage: "general.create.conflict"},
		CodeValidationFailed:        {Code: CodeValidationFailed, DefaultStatus: http.StatusUnprocessableEntity, DefaultMessage: "general.validation.failure"},
		CodeReady:                   {Code: CodeReady, DefaultStatus: http.StatusOK, DefaultMessage: "general.success"},
		CodeNotReady:                {Code: CodeNotReady, DefaultStatus: http.StatusServiceUnavailable, DefaultMessage: "auth.account.unavailable"},
		CodeTooManyRequests:         {Code: CodeTooManyRequests, DefaultStatus: http.StatusTooManyRequests, DefaultMessage: "general.rate_limit.exceeded"},
		CodeAccountTokenInvalid:     {Code: CodeAccountTokenInvalid, DefaultStatus: http.StatusBadRequest, DefaultMessage: "auth.account.token_invalid"},
		CodeAccountPasswordRejected: {Code: CodeAccountPasswordRejected, DefaultStatus: http.StatusUnprocessableEntity, DefaultMessage: "auth.account.password_rejected"},
		CodeInternal:                {Code: CodeInternal, DefaultStatus: http.StatusInternalServerError, DefaultMessage: "general.update.failure"},
		CodeGeneral:                 {Code: CodeGeneral, DefaultStatus: http.StatusInternalServerError, DefaultMessage: "general.update.failure"},
	}
)

// RegisterCode registers or overrides a response/error code metadata entry,
// allowing services to define domain-specific codes (e.g., SRV-01-001).
func RegisterCode(code string, defaultStatus int, defaultMessage string) {
	if code == "" {
		return
	}
	if defaultStatus <= 0 {
		defaultStatus = http.StatusInternalServerError
	}
	codeMu.Lock()
	codeRegistry[code] = CodeMeta{
		Code:           code,
		DefaultStatus:  defaultStatus,
		DefaultMessage: defaultMessage,
	}
	codeMu.Unlock()
}

// LookupCode returns metadata for a registered response code.
func LookupCode(code string) (CodeMeta, bool) {
	codeMu.RLock()
	meta, ok := codeRegistry[code]
	codeMu.RUnlock()
	return meta, ok
}

// ErrorForCode builds an *APIError using metadata registered via RegisterCode,
// falling back to 500 CodeGeneral when the code is unknown.
func ErrorForCode(code string, params ...dictionary.Params) *APIError {
	meta, ok := LookupCode(code)
	if !ok {
		return Internal(code).WithParams(firstParams(params))
	}
	return NewError(meta.DefaultStatus, meta.Code, meta.DefaultMessage).WithParams(firstParams(params))
}
