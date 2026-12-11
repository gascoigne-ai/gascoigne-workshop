package request

import "testing"

func TestWithDefaultSchemeAddsTheSchemeOnlyWhenTheURLHasNone(t *testing.T) {
	tests := []struct {
		name, raw, scheme, want string
	}{
		{"bare host and path", "example.com/a", "https", "https://example.com/a"},
		{"host and port", "localhost:8080/x", "https", "https://localhost:8080/x"},
		{"IPv4 and port", "127.0.0.1:80", "https", "https://127.0.0.1:80"},
		{"IPv6 and port", "[::1]:8080", "https", "https://[::1]:8080"},
		{"scheme-relative", "//h/p", "https", "https://h/p"},
		{"surrounding spaces", "  example.com  ", "https", "https://example.com"},
		{"colon in the path", "example.com/a:b", "https", "https://example.com/a:b"},
		{"websocket default", "api.test", "wss", "wss://api.test"},
		{"has https", "https://example.com", "https", "https://example.com"},
		{"has http", "http://localhost:8080", "https", "http://localhost:8080"},
		{"upper-case scheme", "HTTP://x", "https", "HTTP://x"},
		{"other scheme", "ftp://x", "https", "ftp://x"},
		{"grpc scheme", "grpc://h", "https", "grpc://h"},
		{"stdio command", "stdio:/bin/true", "https", "stdio:/bin/true"},
		{"empty stdio", "stdio:", "https", "stdio:"},
		{"leading variable", "{{base}}/users", "https", "{{base}}/users"},
		{"spaced leading variable", "  {{base}}", "https", "  {{base}}"},
		{"empty", "", "https", ""},
		{"blank", "  ", "https", "  "},
		{"no default", "example.com", "", "example.com"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := WithDefaultScheme(test.raw, test.scheme); got != test.want {
				t.Errorf("WithDefaultScheme(%q, %q) = %q, want %q", test.raw, test.scheme, got, test.want)
			}
		})
	}
}

// A URL comes from the field, an import or a collection file: adding the
// scheme never panics, and a second pass changes nothing.
func FuzzWithDefaultScheme(fuzz *testing.F) {
	for _, seed := range []string{"example.com", "localhost:8080/x", "//h", "stdio:", "{{base}}", "[::1]:1", " a:b ", ""} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(t *testing.T, raw string) {
		once := WithDefaultScheme(raw, "https")
		if twice := WithDefaultScheme(once, "https"); twice != once {
			t.Fatalf("%q -> %q -> %q", raw, once, twice)
		}
	})
}
