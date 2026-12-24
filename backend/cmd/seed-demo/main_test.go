package main

import (
	"strings"
	"testing"
)

func TestRequiredDemoPasswordEnforcesBcryptLength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "short", password: strings.Repeat("x", 11), wantErr: true},
		{name: "minimum length", password: strings.Repeat("x", 12)},
		{name: "bcrypt maximum", password: strings.Repeat("x", 72)},
		{name: "longer than bcrypt maximum", password: strings.Repeat("x", 73), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DEMO_PASSWORD_TEST", test.password)
			password, err := requiredDemoPassword("DEMO_PASSWORD_TEST")
			if test.wantErr {
				if err == nil {
					t.Fatal("requiredDemoPassword() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("requiredDemoPassword() error = %v, want nil", err)
			}
			if password != test.password {
				t.Fatal("requiredDemoPassword() changed the password")
			}
		})
	}
}
