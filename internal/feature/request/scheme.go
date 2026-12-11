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
