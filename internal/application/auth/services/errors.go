package services

import "errors"

var (
	ErrAuthenticationFailed = errors.New("failed to authenticate")
	ErrTenantNotFound       = errors.New("tenant identifier does not exist")
	ErrInvalidCredentials   = errors.New("username/email or password is incorrect")
)
