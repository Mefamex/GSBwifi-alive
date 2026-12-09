package portal

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
)

// ErrorCode is a stable, classified error identifier safe for status output.
type ErrorCode string

const (
	CodeNone               ErrorCode = ""
	CodeTLSError           ErrorCode = "tls_error"
	CodeTimeout            ErrorCode = "timeout"
	CodeCrossHostRedirect  ErrorCode = "cross_host_redirect"
	CodeInvalidCredentials ErrorCode = "invalid_credentials"
	// CodeLoginFailed is a login that did not succeed but was not a confirmed credential rejection; it is retried with backoff.
	CodeLoginFailed     ErrorCode = "login_failed"
	CodeCaptchaRequired ErrorCode = "captcha_required"
	CodeHTTPError       ErrorCode = "http_error"
	CodeNetworkError    ErrorCode = "network_error"
)

// Error is a classified portal error. It never contains a response body.
type Error struct {
	Code ErrorCode
	Err  error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// CodeOf extracts the classified code from err.
func CodeOf(err error) ErrorCode {
	if err == nil {
		return CodeNone
	}
	var portalErr *Error
	if errors.As(err, &portalErr) {
		return portalErr.Code
	}
	return CodeNetworkError
}

func classify(err error) *Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{Code: CodeTimeout, Err: err}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return &Error{Code: CodeTimeout, Err: err}
	}
	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return &Error{Code: CodeTLSError, Err: err}
	}
	var unknownAuthority x509.UnknownAuthorityError
	if errors.As(err, &unknownAuthority) {
		return &Error{Code: CodeTLSError, Err: err}
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return &Error{Code: CodeTLSError, Err: err}
	}
	var invalidCert x509.CertificateInvalidError
	if errors.As(err, &invalidCert) {
		return &Error{Code: CodeTLSError, Err: err}
	}
	return &Error{Code: CodeNetworkError, Err: err}
}
