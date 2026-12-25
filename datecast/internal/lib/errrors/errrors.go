
package errrors

import "errors"

var (
	ErrURLNotFound = errors.New("url not found")
	ErrURLExists   = errors.New("url exists")

	ErrIPNotFound = errors.New("ip not found")
	ErrIPExists   = errors.New("ip exists")

	ErrEmailExists    = errors.New("email exists")
	ErrUsernameExists = errors.New("username exists")
	ErrUserNotFound   = errors.New("user not found")

	ErrRefreshTokenExists   = errors.New("refresh token exists")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")

	ErrClickExists   = errors.New("click exists")
	ErrClickNotFound = errors.New("alias not found")
)
