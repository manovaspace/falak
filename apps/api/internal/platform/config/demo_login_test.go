package config

import (
	"strings"
	"testing"
)

const demoTestSecret = "demo-config-secret-value"

func TestDemoLoginAccountsFromEnv(t *testing.T) {
	cases := []struct {
		name  string
		env   string
		value string
		ok    bool
		roles []string
	}{
		{name: "unset is off", value: "", ok: true},
		{name: "blank is off", value: "   ", ok: true},
		{
			name:  "valid owner account",
			value: `{"owner":{"identifier":"+989120000001","password":"` + demoTestSecret + `"}}`,
			ok:    true, roles: []string{"owner"},
		},
		{
			name:  "several roles with hyphen",
			value: `{"site-admin":{"identifier":"a","password":"b"},"owner":{"identifier":"c","password":"d"}}`,
			ok:    true, roles: []string{"owner", "site-admin"},
		},
		{name: "invalid JSON", value: `{"owner":` + demoTestSecret, ok: false},
		{name: "not an object", value: `["` + demoTestSecret + `"]`, ok: false},
		{name: "empty object", value: `{}`, ok: false},
		{name: "null", value: `null`, ok: false},
		{name: "bad role key uppercase", value: `{"Owner":{"identifier":"a","password":"` + demoTestSecret + `"}}`, ok: false},
		{name: "bad role key too short", value: `{"o":{"identifier":"a","password":"` + demoTestSecret + `"}}`, ok: false},
		{name: "bad role key with space", value: `{"own er":{"identifier":"a","password":"` + demoTestSecret + `"}}`, ok: false},
		{name: "empty password", value: `{"owner":{"identifier":"a","password":""}}`, ok: false},
		{name: "blank password", value: `{"owner":{"identifier":"a","password":"   "}}`, ok: false},
		{name: "empty identifier", value: `{"owner":{"identifier":" ","password":"` + demoTestSecret + `"}}`, ok: false},
		{name: "wrong field type", value: `{"owner":{"identifier":5,"password":"` + demoTestSecret + `"}}`, ok: false},
		{name: "production refused", env: "production", value: `{"owner":{"identifier":"a","password":"b"}}`, ok: false},
		{name: "prod refused", env: " PROD ", value: `{"owner":{"identifier":"a","password":"b"}}`, ok: false},
		{name: "production refused even when invalid", env: "production", value: `not json`, ok: false},
		{name: "staging allowed", env: "staging", value: `{"owner":{"identifier":"a","password":"b"}}`, ok: true, roles: []string{"owner"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DEMO_FAST_LOGIN_ACCOUNTS", tc.value)
			t.Setenv("DEPLOYMENT_ENVIRONMENT", tc.env)
			accounts, err := DemoLoginAccountsFromEnv()
			if (err == nil) != tc.ok {
				t.Fatalf("DemoLoginAccountsFromEnv() error = %v, want ok=%v", err, tc.ok)
			}
			if err != nil {
				if strings.Contains(err.Error(), demoTestSecret) || strings.Contains(err.Error(), tc.value) {
					t.Fatalf("error echoes the env value: %v", err)
				}
				return
			}
			if len(accounts) != len(tc.roles) {
				t.Fatalf("accounts = %v, want roles %v", accounts, tc.roles)
			}
			for _, role := range tc.roles {
				if _, ok := accounts[role]; !ok {
					t.Fatalf("accounts missing role %q: %v", role, accounts)
				}
			}
		})
	}
}

func TestDemoLoginAccountsFromEnvTrimsIdentifierAndKeepsPassword(t *testing.T) {
	t.Setenv("DEPLOYMENT_ENVIRONMENT", "")
	t.Setenv("DEMO_FAST_LOGIN_ACCOUNTS", `{"owner":{"identifier":" +989120000001 ","password":" pass word "}}`)
	accounts, err := DemoLoginAccountsFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	owner := accounts["owner"]
	if owner.Identifier != "+989120000001" || owner.Password != " pass word " {
		t.Fatalf("owner = %+v, want trimmed identifier and unchanged password", owner)
	}
}
