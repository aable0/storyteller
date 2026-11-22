// Package config reads the backend's settings from environment variables
// and checks them once at startup, so a missing or invalid value stops
// the server immediately instead of causing a confusing failure later.
package config

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// minSecretKeyLength is the shortest SECRET_KEY accepted. HS256 signs
// with a 256-bit key, so anything shorter than 32 bytes weakens it.
const minSecretKeyLength = 32

const defaultPort = "3000"

// Config holds every setting the backend needs.
type Config struct {
	DatabaseURL string   // POSTGRES_URL
	SecretKey   string   // SECRET_KEY, used to sign JWTs
	Production  bool     // PRODUCTION; true makes cookies Secure (HTTPS only)
	Port        string   // PORT
	CORSOrigins []string // CORS_ORIGINS, comma-separated
	// RegistrationCode (REGISTRATION_CODE) is the code a new user must
	// give to sign up, shared among the friends. Empty means anyone can.
	RegistrationCode string
	// VAPID identifies this server to the browsers' push services (Web
	// Push). All three empty means push notifications are off; generate
	// the key pair with `go run ./cmd/vapid`.
	VAPIDPublicKey  string // VAPID_PUBLIC_KEY, base64url
	VAPIDPrivateKey string // VAPID_PRIVATE_KEY, base64url, a secret
	VAPIDSubject    string // VAPID_SUBJECT: how push services reach the owner, https:… or mailto:…
}

// PushEnabled reports whether the VAPID keys are set, i.e. whether the
// server sends push notifications.
func (c Config) PushEnabled() bool {
	return c.VAPIDPrivateKey != ""
}

// Load reads backend/.env (if it exists) into the environment and then
// builds the Config from the environment. A missing .env file is fine:
// in production the variables are set directly, not through a file.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}
	return FromEnv()
}

// FromEnv builds and validates the Config from environment variables.
// All problems are reported together, so you can fix them in one go.
func FromEnv() (Config, error) {
	var cfg Config
	var problems []error

	cfg.DatabaseURL = os.Getenv("POSTGRES_URL")
	if cfg.DatabaseURL == "" {
		problems = append(problems, errors.New("POSTGRES_URL is required"))
	}

	cfg.SecretKey = os.Getenv("SECRET_KEY")
	if len(cfg.SecretKey) < minSecretKeyLength {
		problems = append(problems, fmt.Errorf(
			"SECRET_KEY must be at least %d characters (generate one with: openssl rand -base64 48)",
			minSecretKeyLength))
	}

	// Unset means production. Forgetting the variable should give the
	// safer behaviour (Secure cookies), not the more permissive one.
	cfg.Production = true
	if v, ok := os.LookupEnv("PRODUCTION"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			problems = append(problems, fmt.Errorf("PRODUCTION must be true or false, got %q", v))
		}
		cfg.Production = b
	}

	cfg.Port = os.Getenv("PORT")
	if cfg.Port == "" {
		cfg.Port = defaultPort
	} else if n, err := strconv.Atoi(cfg.Port); err != nil || n < 1 || n > 65535 {
		problems = append(problems, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", cfg.Port))
	}

	origins, err := parseOrigins(os.Getenv("CORS_ORIGINS"))
	if err != nil {
		problems = append(problems, err)
	}
	cfg.CORSOrigins = origins

	// Optional. Surrounding spaces are dropped, as they are from the code
	// people type, so a stray space in .env can't lock everyone out.
	cfg.RegistrationCode = strings.TrimSpace(os.Getenv("REGISTRATION_CODE"))

	cfg.VAPIDPublicKey = strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	cfg.VAPIDPrivateKey = strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	cfg.VAPIDSubject = strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
	problems = append(problems, checkVAPID(cfg)...)

	if len(problems) > 0 {
		return Config{}, errors.Join(problems...)
	}
	return cfg, nil
}

// The sizes of a P-256 key pair: the public key is an uncompressed point
// (0x04, then X and Y), the private key a 32-byte number.
const (
	vapidPublicKeyLength  = 65
	vapidPrivateKeyLength = 32
)

// checkVAPID checks the push settings: either none of them (push off)
// or all three, with keys that decode to a P-256 key pair.
func checkVAPID(cfg Config) []error {
	set := 0
	for _, v := range []string{cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject} {
		if v != "" {
			set++
		}
	}
	if set == 0 {
		return nil
	}
	if set < 3 {
		return []error{errors.New(
			"VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY and VAPID_SUBJECT go together: set all three, or none to turn push off")}
	}
	var problems []error
	if n := base64URLLength(cfg.VAPIDPublicKey); n != vapidPublicKeyLength {
		problems = append(problems, errors.New(
			"VAPID_PUBLIC_KEY must be a base64url P-256 public key (generate the pair with: go run ./cmd/vapid)"))
	}
	if n := base64URLLength(cfg.VAPIDPrivateKey); n != vapidPrivateKeyLength {
		problems = append(problems, errors.New(
			"VAPID_PRIVATE_KEY must be a base64url P-256 private key (generate the pair with: go run ./cmd/vapid)"))
	}
	// The browsers subscribe with the public key and the server signs
	// with the private one, so a mismatched pair would make every push
	// service refuse every message, with nothing but log lines to show.
	if len(problems) == 0 && !vapidKeysMatch(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey) {
		problems = append(problems, errors.New(
			"VAPID_PUBLIC_KEY and VAPID_PRIVATE_KEY aren't one pair: copy both lines from the same go run ./cmd/vapid"))
	}
	// Push services (Apple's especially) reject a message whose subject
	// isn't a contact URL.
	if !strings.HasPrefix(cfg.VAPIDSubject, "https://") && !strings.HasPrefix(cfg.VAPIDSubject, "mailto:") {
		problems = append(problems, fmt.Errorf(
			"VAPID_SUBJECT must start with https:// or mailto:, got %q", cfg.VAPIDSubject))
	}
	return problems
}

// vapidKeysMatch reports whether the public key belongs to the private
// one (both already checked to decode to the right sizes).
func vapidKeysMatch(public, private string) bool {
	pub, err1 := base64.RawURLEncoding.DecodeString(strings.TrimRight(public, "="))
	priv, err2 := base64.RawURLEncoding.DecodeString(strings.TrimRight(private, "="))
	if err1 != nil || err2 != nil {
		return false
	}
	key, err := ecdh.P256().NewPrivateKey(priv)
	if err != nil {
		return false
	}
	return bytes.Equal(key.PublicKey().Bytes(), pub)
}

// base64URLLength is the number of bytes s decodes to as base64url
// (with or without padding), or -1 if it isn't base64url.
func base64URLLength(s string) int {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
	if err != nil {
		return -1
	}
	return len(b)
}

// parseOrigins splits a comma-separated list like
// "http://localhost:5173, https://example.com" and checks each entry.
func parseOrigins(raw string) ([]string, error) {
	var origins []string
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		// The auth cookie needs credentialed CORS requests, and browsers
		// (and Fiber) refuse to combine those with a wildcard origin.
		if origin == "*" {
			return nil, errors.New("CORS_ORIGINS can't be \"*\" because the API uses cookies; list the exact origins")
		}
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || (u.Path != "" && u.Path != "/") {
			return nil, fmt.Errorf("CORS_ORIGINS entry %q must look like http://host[:port]", origin)
		}
		origins = append(origins, strings.TrimSuffix(origin, "/"))
	}
	if len(origins) == 0 {
		return nil, errors.New("CORS_ORIGINS is required (e.g. http://localhost:5173)")
	}
	return origins, nil
}
