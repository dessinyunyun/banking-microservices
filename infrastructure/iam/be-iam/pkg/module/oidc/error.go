package oidc

import "fmt"

type ProtocolError struct {
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
	RedirectURI string `json:"-"`
	State       string `json:"-"`
	Cause       error  `json:"-"`
}

func (e *ProtocolError) Error() string {
	if e.Description == "" {
		return e.Code
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Description)
}

func (e *ProtocolError) Unwrap() error {
	return e.Cause
}

func (e *ProtocolError) OAuthErrorCode() string {
	return e.Code
}

func protocolError(code, description string, cause error) *ProtocolError {
	return &ProtocolError{Code: code, Description: description, Cause: cause}
}

func redirectableProtocolError(code, description, redirectURI, state string, cause error) *ProtocolError {
	err := protocolError(code, description, cause)
	err.RedirectURI = redirectURI
	err.State = state
	return err
}
