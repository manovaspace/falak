package identity

import "testing"

func TestSignupIdentifierSplitsIntoPhoneOrEmail(t *testing.T) {
	cases := []struct{ in, phone, email string }{
		{"+989121234567", "+989121234567", ""},
		{" new@example.test ", "", "new@example.test"},
		{"", "", ""},
		{"username", "", ""},
	}
	for _, c := range cases {
		if got := phoneOrEmpty(c.in); got != c.phone {
			t.Errorf("phoneOrEmpty(%q) = %q, want %q", c.in, got, c.phone)
		}
		if got := emailOrEmpty(c.in); got != c.email {
			t.Errorf("emailOrEmpty(%q) = %q, want %q", c.in, got, c.email)
		}
	}
}
