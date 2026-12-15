package request

import "strings"

// WithDefaultScheme is raw with scheme added when raw has none, as a user
// types "example.com/a" for "https://example.com/a". It returns raw unchanged
// when scheme is empty, raw is blank, raw has a scheme (stdio: counts) or raw
// starts with a variable: the variable owns the scheme, since one URL serves
// several environments and prefixing the raw text would give
// https://https://... in one whose variable already has it. Surrounding
// spaces go only when a scheme is added.
//
// url.Parse is not used to find a scheme: it reads "localhost:8080" as the
// scheme "localhost". Rejected: adding the default to the expanded URL at
// send time only (invisible and never saved, the user's answer). Revisit when
// users ask for http on loopback hosts or a protocol needs two defaults.
func WithDefaultScheme(raw, scheme string) string {
	trimmed := strings.TrimSpace(raw)
	if scheme == "" || trimmed == "" || strings.HasPrefix(trimmed, "{{") {
		return raw
	}
	if strings.HasPrefix(trimmed, "//") {
		return scheme + ":" + trimmed
	}
	if hasScheme(trimmed) {
		return raw
	}
	return scheme + "://" + trimmed
}

// hasScheme reports whether text starts with a URL scheme and a colon
// (RFC 3986: a letter, then letters, digits, "+", "-" or "."). A colon
// followed only by digits up to the path is a port, as in "localhost:8080/x".
func hasScheme(text string) bool {
	colon := strings.IndexByte(text, ':')
	if colon < 1 || !isSchemeName(text[:colon]) {
		return false
	}
	rest := text[colon+1:]
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	return rest == "" || strings.Trim(rest, "0123456789") != ""
}

// isSchemeName reports whether name is a scheme: a letter, then letters,
// digits, "+", "-" or ".".
func isSchemeName(name string) bool {
	for i, char := range name {
		letter := 'a' <= char && char <= 'z' || 'A' <= char && char <= 'Z'
		if i == 0 && !letter {
			return false
		}
		if !letter && !('0' <= char && char <= '9') && !strings.ContainsRune("+-.", char) {
			return false
		}
	}
	return true
}

// SwitchScheme is raw with its scheme moved to the one of another protocol,
// keeping the TLS variant: https becomes wss for a WebSocket and back, http
// becomes ws. Host, port, path, query and leading spaces stay, and the new
// scheme is written in lower case. raw comes back unchanged when it has no
// scheme (the default one is added on send), starts with a variable (it owns
// the scheme, as in WithDefaultScheme), has a scheme no protocol uses (stdio:,
// ftp:), has none of "//" after it, or when to names no scheme.
//
// A scheme is looked up in every row of Protocols, not only the old
// protocol's, because the URL may carry the scheme of a protocol it was
// switched away from by hand. Revisit when two protocols use one scheme with
// different meaning (http is REST, SSE and MCP today, and all three are read
// the same way).
func SwitchScheme(raw string, to SchemePair) string {
	trimmed := strings.TrimLeft(raw, " \t")
	if strings.HasPrefix(trimmed, "{{") || !hasScheme(trimmed) {
		return raw
	}
	colon := strings.IndexByte(trimmed, ':')
	rest := trimmed[colon+1:]
	if !strings.HasPrefix(rest, "//") {
		return raw
	}
	secure, known := schemeVariant(strings.ToLower(trimmed[:colon]))
	if !known {
		return raw
	}
	scheme := to.Plain
	if secure {
		scheme = to.Secure
	}
	if scheme == "" {
		return raw
	}
	return raw[:len(raw)-len(trimmed)] + scheme + ":" + rest
}

// schemeVariant says whether name is the TLS scheme of a protocol, and whether
// any protocol has it at all.
func schemeVariant(name string) (secure, known bool) {
	for _, info := range Protocols {
		if name == info.Schemes.Plain && name != "" {
			return false, true
		}
		if name == info.Schemes.Secure && name != "" {
			return true, true
		}
	}
	return false, false
}
