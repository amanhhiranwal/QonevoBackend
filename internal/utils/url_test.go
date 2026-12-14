package utils

import "testing"

func TestNormalizeWebsiteURL(t *testing.T) {

	valid := map[string]string{
		"":                            "",
		"   ":                         "",
		"example.com":                 "https://example.com",
		"www.example.com":             "https://www.example.com",
		"WWW.Example.COM/Path":        "https://www.example.com/Path",
		"http://example.com":          "http://example.com",
		"https://example.co.in/a?b=1": "https://example.co.in/a?b=1",
		"//example.com":               "https://example.com",
		"example.com:8080/x":          "https://example.com:8080/x",
		"sub.domain.example.org":      "https://sub.domain.example.org",
	}

	for in, want := range valid {
		got, err := NormalizeWebsiteURL(in)
		if err != nil || got != want {
			t.Errorf("NormalizeWebsiteURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}

	invalid := []string{
		"not a url",
		"localhost",
		"example",
		"javascript:alert(1)",
		"ftp://example.com",
		"http://",
		"https://-bad.com",
		"exa mple.com",
		"mailto:a@b.com",
	}

	for _, in := range invalid {
		if got, err := NormalizeWebsiteURL(in); err == nil {
			t.Errorf("NormalizeWebsiteURL(%q) = %q; want error", in, got)
		}
	}
}
