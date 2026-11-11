package domain

import "testing"

func TestNormalizeMerchantName(t *testing.T) {
	cases := map[string]string{
		"Netflix":         "netflix",
		"NETFLIX.COM":     "netflix",
		"Netflix.com":     "netflix",
		"  NETFLIX  ":     "netflix",
		"Okko.tv":         "okko",
		"YANDEX*PLUS":     "yandex plus",
		"Яндекс Плюс":     "яндекс плюс",
		"APPLE.COM/BILL":  "apple bill",
		"Google YouTube":  "google youtube",
		"NETFLIX.COM AMS": "netflix ams",
		"":                "",
		"***":             "",
	}
	for in, want := range cases {
		if got := NormalizeMerchantName(in); got != want {
			t.Errorf("NormalizeMerchantName(%q) = %q, want %q", in, got, want)
		}
	}
}
