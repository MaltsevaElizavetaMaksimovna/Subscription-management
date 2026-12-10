package avatar

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Подпись запросов AWS Signature Version 4 (заголовок Authorization) - ровно то, что нужно для PUT/DELETE
// объекта в S3-совместимом хранилище. Реализация проверяется на примерах из документации AWS (sigv4_test.go).

const (
	sigAlgorithm = "AWS4-HMAC-SHA256"
	amzDateFmt   = "20060102T150405Z"
)

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// uriEncode кодирует по правилам AWS: не кодируются A-Z a-z 0-9 - _ . ~ (и / в пути).
func uriEncode(s string, keepSlash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		case c == '/' && keepSlash:
			b.WriteByte(c)
		default:
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}

// signV4 добавляет к req заголовки x-amz-date и Authorization. Подписываются заголовки из signed
// (имена в любом регистре) плюс host; значения берутся из req.Header, host - из req.Host/URL.
// x-amz-content-sha256 должен быть выставлен вызывающим и присутствовать в signed.
func signV4(req *http.Request, payloadHash, accessKey, secret, region, service string, now time.Time, signed []string) {
	amzDate := now.UTC().Format(amzDateFmt)
	date := amzDate[:8]
	req.Header.Set("x-amz-date", amzDate)

	names := map[string]bool{"host": true, "x-amz-date": true}
	for _, n := range signed {
		names[strings.ToLower(n)] = true
	}
	var list []string
	for n := range names {
		list = append(list, n)
	}
	sort.Strings(list)

	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	var canonHeaders strings.Builder
	for _, n := range list {
		v := host
		if n != "host" {
			v = strings.Join(strings.Fields(strings.Join(req.Header.Values(n), ",")), " ")
		}
		canonHeaders.WriteString(n + ":" + v + "\n")
	}
	signedHeaders := strings.Join(list, ";")

	// S3: путь кодируется один раз (без двойного кодирования), query в нашем случае пустой
	canonical := strings.Join([]string{
		req.Method, uriEncode(req.URL.Path, true), req.URL.RawQuery, canonHeaders.String(), signedHeaders, payloadHash,
	}, "\n")

	scope := date + "/" + region + "/" + service + "/aws4_request"
	toSign := strings.Join([]string{sigAlgorithm, amzDate, scope, sha256Hex([]byte(canonical))}, "\n")

	key := hmacSHA256([]byte("AWS4"+secret), date)
	key = hmacSHA256(key, region)
	key = hmacSHA256(key, service)
	key = hmacSHA256(key, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(key, toSign))

	req.Header.Set("Authorization", sigAlgorithm+" Credential="+accessKey+"/"+scope+
		",SignedHeaders="+signedHeaders+",Signature="+signature)
}
