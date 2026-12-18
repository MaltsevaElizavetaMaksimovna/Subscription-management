package config

import (
	"os"
	"path/filepath"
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
		Avatar:   AvatarConfig{Storage: "local", LocalDir: "./media"},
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

func TestValidate_PushHour(t *testing.T) {
	for _, h := range []int{0, 6, 23} {
		c := validBase()
		c.Push.DailyHourUTC = h
		if err := c.Validate(); err != nil {
			t.Errorf("hour %d rejected: %v", h, err)
		}
	}
	for _, h := range []int{-1, 24} {
		c := validBase()
		c.Push.DailyHourUTC = h
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "PUSH_DAILY_HOUR_UTC") {
			t.Errorf("hour %d: err = %v", h, err)
		}
	}
}

func TestPushCredentials(t *testing.T) {
	if (PushConfig{}).Configured() {
		t.Error("empty config must not be configured")
	}
	if _, err := (PushConfig{}).Credentials(); err == nil {
		t.Error("expected error without credentials")
	}
	p := PushConfig{FCMCredentialsJSON: `{"a":1}`, FCMCredentialsFile: "/nonexistent"}
	if b, err := p.Credentials(); err != nil || string(b) != `{"a":1}` || !p.Configured() {
		t.Errorf("JSON must win over file: %q, %v", b, err)
	}
	f := filepath.Join(t.TempDir(), "sa.json")
	if err := os.WriteFile(f, []byte(`{"b":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := (PushConfig{FCMCredentialsFile: f}).Credentials(); err != nil || string(b) != `{"b":2}` {
		t.Errorf("file: %q, %v", b, err)
	}
	if _, err := (PushConfig{FCMCredentialsFile: f + ".missing"}).Credentials(); err == nil {
		t.Error("missing file must be an error")
	}
}

func s3Avatar() AvatarConfig {
	return AvatarConfig{
		Storage: "s3", S3Endpoint: "https://s3.example.com", S3Bucket: "b", S3AccessKeyID: "id", S3SecretAccessKey: "secret",
		PublicBaseURL: "https://cdn.example.com", LocalDir: "./media",
	}
}

func TestValidate_Avatar(t *testing.T) {
	c := validBase()
	c.Avatar = s3Avatar()
	if err := c.Validate(); err != nil {
		t.Fatalf("valid s3 config rejected: %v", err)
	}
	for name, mod := range map[string]func(*AvatarConfig){
		"unknown storage":  func(a *AvatarConfig) { a.Storage = "ftp" },
		"empty storage":    func(a *AvatarConfig) { a.Storage = "" },
		"s3 no endpoint":   func(a *AvatarConfig) { a.S3Endpoint = "" },
		"s3 bad endpoint":  func(a *AvatarConfig) { a.S3Endpoint = "s3.example.com" },
		"s3 no bucket":     func(a *AvatarConfig) { a.S3Bucket = "" },
		"s3 no key id":     func(a *AvatarConfig) { a.S3AccessKeyID = "" },
		"s3 no secret":     func(a *AvatarConfig) { a.S3SecretAccessKey = "" },
		"s3 no public url": func(a *AvatarConfig) { a.PublicBaseURL = "" },
		"bad public url":   func(a *AvatarConfig) { a.PublicBaseURL = "cdn.example.com" },
		"local no dir":     func(a *AvatarConfig) { a.Storage, a.LocalDir = "local", "" },
	} {
		c := validBase()
		c.Avatar = s3Avatar()
		mod(&c.Avatar)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "avatar") {
			t.Errorf("%s: err = %v, want an avatar error", name, err)
		}
	}
	local := validBase()
	local.Avatar.PublicBaseURL = "https://api.example.com/media"
	if err := local.Validate(); err != nil {
		t.Errorf("local with public URL: %v", err)
	}
}

func TestEffectivePublicBaseURL(t *testing.T) {
	if got := (AvatarConfig{}).EffectivePublicBaseURL(9090); got != "http://localhost:9090/media" {
		t.Errorf("default = %q", got)
	}
	if got := (AvatarConfig{PublicBaseURL: "https://cdn.example.com"}).EffectivePublicBaseURL(9090); got != "https://cdn.example.com" {
		t.Errorf("explicit = %q", got)
	}
}
