package godoy

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIURL(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{"unset uses production", "", "http://godoy-api:80"},
		{"blank uses production", "  ", "http://godoy-api:80"},
		{"env overrides", "http://godoy-api-val:80", "http://godoy-api-val:80"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(apiURLEnv, tt.env)
			if got := apiURL(); got != tt.want {
				t.Errorf("apiURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRequestsUseEnvURL(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		fmt.Fprint(w, `{"access_token":"abc"}`)
	}))
	defer srv.Close()

	// Set after creating the client: the URL must be resolved per request.
	g := NewGodoy("user", "pass", false)
	t.Setenv(apiURLEnv, srv.URL)

	token, err := g.GetAccessToken()
	if err != nil {
		t.Fatalf("GetAccessToken: %v", err)
	}
	if token != "abc" || path != "/v1/login" {
		t.Errorf("got token %q, path %q", token, path)
	}
}
