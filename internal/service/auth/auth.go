package auth

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"os"
)

// IsAuthorized checks the Basic Authorization header that ddclient sends
// with its login and password.
func IsAuthorized(header string) bool {

	user, password := os.Getenv("DDNS_USER"), os.Getenv("DDNS_PASSWORD")

	if user == "" || password == "" {
		fmt.Println("Error: ", "DDNS_USER or DDNS_PASSWORD not configured")
		return false
	}

	request := http.Request{Header: http.Header{"Authorization": {header}}}

	reqUser, reqPassword, ok := request.BasicAuth()

	if !ok {
		return false
	}

	sameUser := subtle.ConstantTimeCompare([]byte(reqUser), []byte(user)) == 1
	samePassword := subtle.ConstantTimeCompare([]byte(reqPassword), []byte(password)) == 1

	return sameUser && samePassword
}
