
package headers

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/oschwald/geoip2-golang/v2"
)

func GetIP(r *http.Request) (string, error) {
	const op = "headers.GetClientIP"

	fmt.Println(GetUserAgent(r))

	headers := []string{"X-Forwarded-For", "X-Real-IP"}
	for _, header := range headers {
		if ip := r.Header.Get(header); ip != "" {
			if strings.Contains(ip, ",") {
				ip = strings.Split(ip, ",")[0]
			}
			return strings.TrimSpace(ip), nil
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return host, nil
}

func GetCookieValue(r *http.Request, name string) (string, error) {
	const op = "headers.GetCookieValue"

	cookie, err := r.Cookie(name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	return cookie.Value, nil
}

func GetUserAgent(r *http.Request) string {
	return r.UserAgent()
}

func GetReferer(r *http.Request) string {
	return r.Referer()
}

func getDB() (*geoip2.Reader, error) {
	const op = "headers.getDB"

	db, err := geoip2.Open("GeoIP2-City.mmdb")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return db, nil
}
