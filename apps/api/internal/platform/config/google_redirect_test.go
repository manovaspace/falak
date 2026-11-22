package config

import "testing"

func TestGoogleRedirectURIFromEnv(t *testing.T) {
	cases := []struct {
		name, env, value string
		ok               bool
	}{
		{"unset is off", "", "", true},
		{"https callback", "", "https://auth.falak.demo.manova.space/api/v1/sso/google/callback", true},
		{"http on localhost in local deployment", "local", "http://localhost:10101/api/v1/sso/google/callback", true},
		{"http on localhost refused in production", "production", "http://localhost:10101/api/v1/sso/google/callback", false},
		{"http refused for a public host", "local", "http://auth.falak.test/api/v1/sso/google/callback", false},
		{"wrong path refused", "", "https://auth.falak.demo.manova.space/api/v1/sso/callback", false},
		{"query refused", "", "https://auth.falak.demo.manova.space/api/v1/sso/google/callback?x=1", false},
		{"userinfo refused", "", "https://user@auth.falak.demo.manova.space/api/v1/sso/google/callback", false},
		{"not a URL", "", "callback", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOOGLE_REDIRECT_URI", tc.value)
			t.Setenv("DEPLOYMENT_ENVIRONMENT", tc.env)
			_, err := GoogleRedirectURIFromEnv()
			if (err == nil) != tc.ok {
				t.Fatalf("GoogleRedirectURIFromEnv(%q, env=%q) error = %v, want ok=%v", tc.value, tc.env, err, tc.ok)
			}
		})
	}
}
