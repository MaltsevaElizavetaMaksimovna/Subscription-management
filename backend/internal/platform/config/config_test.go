package config

import (
	"strings"
	"testing"
	"time"
)

func validBase() Config {
	return Config{
		Env:      "dev",
		Server:   ServerConfig{Host: "localhost", Port: 8080},
		Database: DatabaseConfig{Host: "h", Port: 5432, Name: "n", Username: "u", SSLMode: "disable", MaxConns: 10},
		Logging:  LoggingConfig{Level: "info"},
		Auth: AuthConfig{
			AccessTTL: 15 * time.Minute, RefreshTTL: 720 * time.Hour, RefreshAbsTTL: 2160 * time.Hour,
			RefreshReuseGrace: 10 * time.Second, MaxSessions: 10,
			ArgonMemoryKiB: 65536, ArgonTime: 3, ArgonThreads: 4,
		},
	}
}

func TestValidate_OK(t *testing.T) {
	c := validBase()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_AuthParams(t *testing.T) {
	c := validBase()
	c.Auth.RefreshAbsTTL = time.Hour // меньше RefreshTTL
	c.Auth.MaxSessions = 0
	c.Auth.TrustedProxyCIDRs = []string{"not-a-cidr"}
	err := c.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"AUTH_REFRESH_ABS_TTL", "AUTH_MAX_SESSIONS", "TRUSTED_PROXY_CIDRS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q must mention %s", err, want)
		}
	}
}

func TestValidateAuth_RequiresSecrets(t *testing.T) {
	c := validBase()
	if err := c.ValidateAuth(); err == nil {
		t.Fatal("expected error for missing secrets")
	}
	c.Auth.JWTPrivateKey = "SECRET-VALUE"
	c.Auth.JWTPublicKeys = []string{"k1:pub"}
	c.Auth.JWTKID, c.Auth.JWTIssuer, c.Auth.JWTAudience = "k1", "iss", "aud"
	if err := c.ValidateAuth(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateAuth_DoesNotLeakSecrets(t *testing.T) {
	c := validBase()
	c.Auth.JWTPrivateKey = "SECRET-VALUE"
	if err := c.ValidateAuth(); err != nil && strings.Contains(err.Error(), "SECRET-VALUE") {
		t.Fatal("error leaks secret")
	}
}
