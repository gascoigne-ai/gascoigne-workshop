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

func TestSwitchSchemeMovesTheSchemeAndKeepsTheRest(t *testing.T) {
	rest, socket, grpc := Protocols[0].Schemes, Protocols[1].Schemes, Protocols[4].Schemes
	tests := []struct {
		name, raw string
		to        SchemePair
		want      string
	}{
		{"plain http to ws", "http://localhost:8080/a?b=1#c", socket, "ws://localhost:8080/a?b=1#c"},
		{"https to wss keeps the TLS", "https://example.com/a", socket, "wss://example.com/a"},
		{"wss back to https", "wss://example.com/a", rest, "https://example.com/a"},
		{"ws back to http", "ws://h:9", rest, "http://h:9"},
		{"https to grpcs", "https://api.test:443", grpc, "grpcs://api.test:443"},
		{"grpc to http", "grpc://h:50051", rest, "http://h:50051"},
		{"upper case becomes lower", "HTTPS://Example.com/A", socket, "wss://Example.com/A"},
		{"same protocol", "https://x", rest, "https://x"},
		{"leading spaces stay", "  http://x/y", socket, "  ws://x/y"},
		{"variable owns the scheme", "{{base}}/x", socket, "{{base}}/x"},
		{"variable alone", "{{base}}", socket, "{{base}}"},
		{"no scheme", "example.com/a", socket, "example.com/a"},
		{"host and port, no scheme", "localhost:8080/x", socket, "localhost:8080/x"},
		{"scheme-relative", "//host/x", socket, "//host/x"},
		{"unknown scheme", "ftp://h/x", socket, "ftp://h/x"},
		{"stdio command", "stdio:/bin/true", rest, "stdio:/bin/true"},
		{"no slashes after the scheme", "http:foo", socket, "http:foo"},
		{"empty", "", socket, ""},
		{"blank", "   ", socket, "   "},
		{"target without a scheme", "https://h", SchemePair{}, "https://h"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SwitchScheme(test.raw, test.to); got != test.want {
				t.Errorf("SwitchScheme(%q) = %q, want %q", test.raw, got, test.want)
			}
		})
	}
}

// Every protocol with a scheme names a plain one and a secure one, and the
// plain and secure names of the table are all different, so a scheme says
// which row and which variant it is.
func TestEverySchemeBelongsToOneVariantOfOneProtocol(t *testing.T) {
	seen := map[string]bool{}
	for _, info := range Protocols {
		if info.Schemes.Plain == "" && info.Schemes.Secure == "" {
			t.Errorf("%s has no scheme", info.Name)
		}
		for _, name := range []string{info.Schemes.Plain, info.Schemes.Secure} {
			if name != "" && seen[name] && name != "http" && name != "https" {
				t.Errorf("scheme %q is in two rows", name)
			}
			seen[name] = true
		}
		if info.DefaultScheme != "" && info.DefaultScheme != info.Schemes.Secure {
			t.Errorf("%s: the default scheme %q is not its TLS one", info.Name, info.DefaultScheme)
		}
	}
}

// A URL comes from the field, an import or a collection file: switching never
// panics, and a second switch to the same protocol changes nothing.
func FuzzSwitchScheme(fuzz *testing.F) {
	for _, seed := range []string{"http://h", "wss://h/x", "grpc://h:1", "stdio:", "{{base}}", "[::1]:1", " a:b ", "", "https:"} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(t *testing.T, raw string) {
		for _, info := range Protocols {
			once := SwitchScheme(raw, info.Schemes)
			if twice := SwitchScheme(once, info.Schemes); twice != once {
				t.Fatalf("%q -> %q -> %q", raw, once, twice)
			}
		}
	})
}
