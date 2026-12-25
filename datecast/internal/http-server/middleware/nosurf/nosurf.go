
package nosurf

import (
	"net/http"

	"github.com/justinas/nosurf"
)

func New() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		csrfHandler := nosurf.New(next)
		csrfHandler.SetBaseCookie(http.Cookie{
			HttpOnly: true,
			Path:     "/",
			Secure:   true,
		})

		return csrfHandler
	}
}
