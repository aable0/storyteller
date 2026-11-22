package config

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// validEnv is a complete, valid configuration. Each test case starts
// from it and changes one variable.
var validEnv = map[string]string{
	"POSTGRES_URL": "postgres://u:p@localhost:5432/db",
	"SECRET_KEY":   strings.Repeat("k", minSecretKeyLength),
	"PRODUCTION":   "false",
	"PORT":         "4000",
	"CORS_ORIGINS": "http://localhost:5173",
}

// unset marks a variable that should be removed from the environment.
const unset = "<unset>"

// setEnv applies validEnv plus the overrides for this test only.
// t.Setenv restores the previous values when the test ends.
func setEnv(t *testing.T, overrides map[string]string) {
	t.Helper()
	for k, v := range validEnv {
		t.Setenv(k, v)
	}
	// The optional settings start unset, whatever the shell running the
	// tests has.
	for _, k := range []string{"REGISTRATION_CODE", "VAPID_PUBLIC_KEY", "VAPID_PRIVATE_KEY", "VAPID_SUBJECT"} {
		if _, ok := overrides[k]; !ok {
			overrides = withUnset(overrides, k)
		}
	}
	for k, v := range overrides {
		t.Setenv(k, "") // registers the restore
		if v == unset {
			if err := os.Unsetenv(k); err != nil {
				t.Fatal(err)
			}
			continue
		}
		t.Setenv(k, v)
	}
}

// withUnset returns a copy of overrides that also unsets key.
func withUnset(overrides map[string]string, key string) map[string]string {
	out := map[string]string{key: unset}
	for k, v := range overrides {
		out[k] = v
	}
	return out
}

func TestFromEnvValid(t *testing.T) {
	setEnv(t, nil)

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Config{
		DatabaseURL: validEnv["POSTGRES_URL"],
		SecretKey:   validEnv["SECRET_KEY"],
		Production:  false,
		Port:        "4000",
		CORSOrigins: []string{"http://localhost:5173"},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		check     func(t *testing.T, cfg Config)
	}{
		{
			name:      "PRODUCTION unset defaults to true",
			overrides: map[string]string{"PRODUCTION": unset},
			check: func(t *testing.T, cfg Config) {
				if !cfg.Production {
					t.Error("Production = false, want true")
				}
			},
		},
		{
			name:      "PRODUCTION=true",
			overrides: map[string]string{"PRODUCTION": "true"},
			check: func(t *testing.T, cfg Config) {
				if !cfg.Production {
					t.Error("Production = false, want true")
				}
			},
		},
		{
			name:      "PORT unset defaults to 3000",
			overrides: map[string]string{"PORT": unset},
			check: func(t *testing.T, cfg Config) {
				if cfg.Port != "3000" {
					t.Errorf("Port = %q, want 3000", cfg.Port)
				}
			},
		},
		{
			name:      "REGISTRATION_CODE unset means open signup",
			overrides: map[string]string{"REGISTRATION_CODE": unset},
			check: func(t *testing.T, cfg Config) {
				if cfg.RegistrationCode != "" {
					t.Errorf("RegistrationCode = %q, want empty", cfg.RegistrationCode)
				}
			},
		},
		{
			name:      "REGISTRATION_CODE is trimmed",
			overrides: map[string]string{"REGISTRATION_CODE": "  tea party \n"},
			check: func(t *testing.T, cfg Config) {
				if cfg.RegistrationCode != "tea party" {
					t.Errorf("RegistrationCode = %q, want %q", cfg.RegistrationCode, "tea party")
				}
			},
		},
		{
			name:      "CORS origins are split and trimmed",
			overrides: map[string]string{"CORS_ORIGINS": " http://localhost:5173 , https://example.com/ ,"},
			check: func(t *testing.T, cfg Config) {
				want := []string{"http://localhost:5173", "https://example.com"}
				if !reflect.DeepEqual(cfg.CORSOrigins, want) {
					t.Errorf("CORSOrigins = %q, want %q", cfg.CORSOrigins, want)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.overrides)
			cfg, err := FromEnv()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tt.check(t, cfg)
		})
	}
}

func TestFromEnvInvalid(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantInErr string
	}{
		{"POSTGRES_URL missing", map[string]string{"POSTGRES_URL": unset}, "POSTGRES_URL is required"},
		{"SECRET_KEY missing", map[string]string{"SECRET_KEY": unset}, "SECRET_KEY must be at least"},
		{"SECRET_KEY too short", map[string]string{"SECRET_KEY": "short"}, "SECRET_KEY must be at least"},
		{"PRODUCTION invalid", map[string]string{"PRODUCTION": "banana"}, "PRODUCTION must be true or false"},
		{"PORT not a number", map[string]string{"PORT": "abc"}, "PORT must be a number"},
		{"PORT out of range", map[string]string{"PORT": "70000"}, "PORT must be a number"},
		{"CORS_ORIGINS missing", map[string]string{"CORS_ORIGINS": unset}, "CORS_ORIGINS is required"},
		{"CORS_ORIGINS wildcard", map[string]string{"CORS_ORIGINS": "*"}, `can't be "*"`},
		{"CORS_ORIGINS no scheme", map[string]string{"CORS_ORIGINS": "localhost:5173"}, "must look like"},
		{"CORS_ORIGINS with path", map[string]string{"CORS_ORIGINS": "http://localhost:5173/app"}, "must look like"},
		{"VAPID only the private key", map[string]string{"VAPID_PRIVATE_KEY": testVAPIDPrivate}, "go together"},
		{"VAPID public key not base64url", vapid(map[string]string{"VAPID_PUBLIC_KEY": "not a key!"}), "VAPID_PUBLIC_KEY must be"},
		{"VAPID public key wrong size", vapid(map[string]string{"VAPID_PUBLIC_KEY": testVAPIDPrivate}), "VAPID_PUBLIC_KEY must be"},
		{"VAPID private key wrong size", vapid(map[string]string{"VAPID_PRIVATE_KEY": testVAPIDPublic}), "VAPID_PRIVATE_KEY must be"},
		{"VAPID subject not a URL", vapid(map[string]string{"VAPID_SUBJECT": "me@example.com"}), "VAPID_SUBJECT must start"},
		{"VAPID keys from two different pairs", vapid(map[string]string{"VAPID_PUBLIC_KEY": otherVAPIDPublic}), "aren't one pair"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.overrides)
			_, err := FromEnv()
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantInErr) {
				t.Errorf("error %q doesn't mention %q", err, tt.wantInErr)
			}
		})
	}
}

// A real VAPID key pair (from go run ./cmd/vapid), only for these tests.
const (
	testVAPIDPublic = "BDUNP7BR_eGkWnDGQn3ZoVXDCiPViN-l17mYzHvbBxf8mGqBR9DAuV3g59i0xJconbSlrnhzx1NEUMFqra9Cq1I"
	// The public half of another pair, which doesn't match testVAPIDPrivate.
	otherVAPIDPublic = "BPKOtN-NhRAivwGDBW_6MiWsE0qgpF7o0IYWuw5L2Nko7elRRKHOt6mQl9dU9zwydN7j2dYBYM7DTsdrEI6hNaU"
	testVAPIDPrivate = "c-oPxvi84gJaO0QALfiz7JQAbTAIt5uFeLgr9R61SH0"
)

// vapid returns a full, valid set of VAPID variables with the
// overrides applied.
func vapid(overrides map[string]string) map[string]string {
	env := map[string]string{
		"VAPID_PUBLIC_KEY":  testVAPIDPublic,
		"VAPID_PRIVATE_KEY": testVAPIDPrivate,
		"VAPID_SUBJECT":     "https://teller.example",
	}
	for k, v := range overrides {
		env[k] = v
	}
	return env
}

func TestFromEnvVAPID(t *testing.T) {
	t.Run("unset means push is off", func(t *testing.T) {
		setEnv(t, nil)
		cfg, err := FromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.PushEnabled() {
			t.Error("PushEnabled() = true without keys")
		}
	})
	for _, subject := range []string{"https://teller.example", "mailto:owner@example.com"} {
		t.Run("all three set, subject "+subject, func(t *testing.T) {
			setEnv(t, vapid(map[string]string{"VAPID_SUBJECT": " " + subject + " "}))
			cfg, err := FromEnv()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !cfg.PushEnabled() || cfg.VAPIDPublicKey != testVAPIDPublic ||
				cfg.VAPIDPrivateKey != testVAPIDPrivate || cfg.VAPIDSubject != subject {
				t.Errorf("got %+v", cfg)
			}
		})
	}
}

func TestFromEnvReportsAllProblems(t *testing.T) {
	setEnv(t, map[string]string{"POSTGRES_URL": unset, "SECRET_KEY": unset})
	_, err := FromEnv()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	for _, want := range []string{"POSTGRES_URL", "SECRET_KEY"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q doesn't mention %s", err, want)
		}
	}
}
