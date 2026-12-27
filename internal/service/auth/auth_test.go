package auth

import (
	"encoding/base64"
	"testing"
)

func basic(credentials string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(credentials))
}

func TestIsAuthorized(t *testing.T) {

	t.Setenv("DDNS_USER", "home")
	t.Setenv("DDNS_PASSWORD", "secret")

	cases := map[string]struct {
		header string
		want   bool
	}{
		"valid credentials": {basic("home:secret"), true},
		"wrong password":    {basic("home:other"), false},
		"wrong user":        {basic("other:secret"), false},
		"no header":         {"", false},
		"not basic":         {"Bearer secret", false},
		"broken base64":     {"Basic ???", false},
	}

	for name, c := range cases {
		if got := IsAuthorized(c.header); got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestIsAuthorizedWithoutConfig(t *testing.T) {

	t.Setenv("DDNS_USER", "")
	t.Setenv("DDNS_PASSWORD", "")

	if IsAuthorized(basic(":")) {
		t.Error("must reject every request when credentials are not configured")
	}
}
