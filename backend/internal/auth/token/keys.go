// Package token выпускает и проверяет access-токены (JWT, подпись EdDSA/Ed25519).
package token

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// decodeKeyMaterial принимает PEM (в т.ч. с литеральными "\n" из env) либо base64 (std/url, с паддингом или без).
func decodeKeyMaterial(s string) (der []byte, isPEM bool, err error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, `\n`, "\n"))
	if s == "" {
		return nil, false, errors.New("empty key")
	}
	if strings.Contains(s, "-----BEGIN") {
		block, _ := pem.Decode([]byte(s))
		if block == nil {
			return nil, true, errors.New("invalid PEM")
		}
		return block.Bytes, true, nil
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, derr := enc.DecodeString(s); derr == nil {
			return b, false, nil
		}
	}
	return nil, false, errors.New("key is neither PEM nor base64")
}

// ParsePrivateKey разбирает приватный ключ Ed25519: PEM (PKCS#8) либо base64 от seed (32 байта)
// или полного ключа (64 байта). Содержимое ключа в сообщения об ошибках не попадает.
func ParsePrivateKey(s string) (ed25519.PrivateKey, error) {
	b, isPEM, err := decodeKeyMaterial(s)
	if err != nil {
		return nil, fmt.Errorf("private key: %w", err)
	}
	if isPEM {
		k, perr := x509.ParsePKCS8PrivateKey(b)
		if perr != nil {
			return nil, errors.New("private key: invalid PKCS#8")
		}
		priv, ok := k.(ed25519.PrivateKey)
		if !ok {
			return nil, errors.New("private key: not an Ed25519 key")
		}
		return priv, nil
	}
	switch len(b) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(b), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(b), nil
	}
	return nil, errors.New("private key: unexpected length")
}

func parsePublicKey(s string) (ed25519.PublicKey, error) {
	b, isPEM, err := decodeKeyMaterial(s)
	if err != nil {
		return nil, err
	}
	if isPEM {
		k, perr := x509.ParsePKIXPublicKey(b)
		if perr != nil {
			return nil, errors.New("invalid PKIX public key")
		}
		pub, ok := k.(ed25519.PublicKey)
		if !ok {
			return nil, errors.New("not an Ed25519 key")
		}
		return pub, nil
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, errors.New("unexpected length")
	}
	return ed25519.PublicKey(b), nil
}

// ParsePublicKeys разбирает список «kid:key» (несколько ключей — для ротации).
func ParsePublicKeys(entries []string) (map[string]ed25519.PublicKey, error) {
	out := make(map[string]ed25519.PublicKey, len(entries))
	for i, e := range entries {
		kid, key, ok := strings.Cut(strings.TrimSpace(e), ":")
		kid = strings.TrimSpace(kid)
		if !ok || kid == "" {
			return nil, fmt.Errorf("public key #%d: expected format kid:key", i+1)
		}
		pub, err := parsePublicKey(key)
		if err != nil {
			return nil, fmt.Errorf("public key %q: %w", kid, err)
		}
		out[kid] = pub
	}
	return out, nil
}
