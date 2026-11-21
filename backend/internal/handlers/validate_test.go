package handlers

import (
	"strings"
	"testing"
)

func TestValidateRegister(t *testing.T) {
	valid := registerRequest{Username: "Alice_1", Email: "alice@example.com", Password: "password1"}
	with := func(change func(*registerRequest)) registerRequest {
		r := valid
		change(&r)
		return r
	}

	tests := []struct {
		name     string
		req      registerRequest
		wantCode string // "" means valid
	}{
		{"valid", valid, ""},

		{"username 3 chars", with(func(r *registerRequest) { r.Username = "abc" }), ""},
		{"username 20 chars", with(func(r *registerRequest) { r.Username = strings.Repeat("a", 20) }), ""},
		{"username 2 chars", with(func(r *registerRequest) { r.Username = "ab" }), codeInvalidUsername},
		{"username 21 chars", with(func(r *registerRequest) { r.Username = strings.Repeat("a", 21) }), codeInvalidUsername},
		{"username empty", with(func(r *registerRequest) { r.Username = "" }), codeInvalidUsername},
		{"username with space", with(func(r *registerRequest) { r.Username = "al ice" }), codeInvalidUsername},
		{"username with dash", with(func(r *registerRequest) { r.Username = "al-ice" }), codeInvalidUsername},
		{"username non-ASCII", with(func(r *registerRequest) { r.Username = "Ayşe" }), codeInvalidUsername},
		{"username surrounding spaces are trimmed", with(func(r *registerRequest) { r.Username = "  alice  " }), ""},

		{"email empty", with(func(r *registerRequest) { r.Email = "" }), codeInvalidEmail},
		{"email no @", with(func(r *registerRequest) { r.Email = "alice.example.com" }), codeInvalidEmail},
		{"email no dot in domain", with(func(r *registerRequest) { r.Email = "alice@localhost" }), codeInvalidEmail},
		{"email trailing dot", with(func(r *registerRequest) { r.Email = "alice@example." }), codeInvalidEmail},
		{"email with display name", with(func(r *registerRequest) { r.Email = "Bob <b@x.com>" }), codeInvalidEmail},
		{"email two @", with(func(r *registerRequest) { r.Email = "a@b@example.com" }), codeInvalidEmail},
		{"email too long", with(func(r *registerRequest) { r.Email = strings.Repeat("a", 250) + "@x.com" }), codeInvalidEmail},
		{"email upper case and spaces", with(func(r *registerRequest) { r.Email = " Alice@Example.COM " }), ""},

		{"password 7 chars", with(func(r *registerRequest) { r.Password = "1234567" }), codePasswordTooShort},
		{"password 8 chars", with(func(r *registerRequest) { r.Password = "12345678" }), ""},
		// 8 characters but 16 bytes: length counts characters, not bytes.
		{"password 8 Turkish chars", with(func(r *registerRequest) { r.Password = "şşşşşşşş" }), ""},
		{"password 72 bytes", with(func(r *registerRequest) { r.Password = strings.Repeat("a", 72) }), ""},
		{"password 73 bytes", with(func(r *registerRequest) { r.Password = strings.Repeat("a", 73) }), codePasswordTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, verr := validateRegister(tt.req)
			got := ""
			if verr != nil {
				got = verr.code
			}
			if got != tt.wantCode {
				t.Errorf("got code %q, want %q", got, tt.wantCode)
			}
		})
	}
}

func TestValidateRegisterNormalizes(t *testing.T) {
	got, verr := validateRegister(registerRequest{
		Username: "  Alice ",
		Email:    " Alice@Example.COM ",
		Password: "  spaces count  ",
	})
	if verr != nil {
		t.Fatalf("unexpected error %+v", verr)
	}
	want := registerRequest{Username: "Alice", Email: "alice@example.com", Password: "  spaces count  "}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
