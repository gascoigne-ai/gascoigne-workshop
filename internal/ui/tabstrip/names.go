package tabstrip

import (
	"strings"
	"unicode"

	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/request"
	"github.com/gascoigne-ai/gascoigne-workshop/internal/feature/workspace/tabs"
)

// maxTip is the longest tooltip of a tab, in runes. The toolkit draws a
// tooltip as one line, and a URL from an imported file has no length limit.
const maxTip = 200

// sharedNames are the names that two or more of the open requests have. They
// compare exactly: names that differ in case already read as different.
func sharedNames(open []*tabs.Tab) map[string]bool {
	seen, shared := map[string]bool{}, map[string]bool{}
	for _, tab := range open {
		name := tab.Req.Name
		shared[name] = seen[name]
		seen[name] = true
	}
	return shared
}

// tooltip is where req is, how it is called and its URL, on one line. The URL
// is the request's own text: expanding {{variables}} would show secrets.
func tooltip(req *request.Request, folders []string) string {
	info := req.Protocol.Info()
	kind := info.Label
	switch {
	case info.Method == request.MethodHTTP:
		kind = req.Method // in full, where the badge shortens DELETE
	case kind == "":
		kind = string(req.Protocol)
	}
	parts := []string{strings.Join(append(folders[:len(folders):len(folders)], req.Name), " / "), kind}
	if req.URL != "" {
		parts = append(parts, req.URL)
	}
	return oneLine(strings.Join(parts, " · "), maxTip)
}

// oneLine is text with control characters as spaces, cut to limit runes with
// the last one an ellipsis.
func oneLine(text string, limit int) string {
	var line strings.Builder
	count := 0
	for _, char := range text {
		if count == limit {
			runes := []rune(line.String())
			return string(runes[:limit-1]) + "…"
		}
		if unicode.IsControl(char) {
			char = ' '
		}
		line.WriteRune(char)
		count++
	}
	return line.String()
}

// initials are the letters the collection tag of a tab shows: the first of
// each of the first two words of name, or the first two of a single word, in
// capitals. Words are runs of letters, digits and marks; a combining mark
// goes with its letter. Capitals are made per rune, so "ß" stays one rune.
// "" when name has no word.
func initials(name string) string {
	words := strings.FieldsFunc(name, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char) && !unicode.IsMark(char)
	})
	var letters []rune
	for _, word := range words {
		for _, char := range word {
			if !unicode.IsMark(char) {
				letters = append(letters, unicode.ToUpper(char))
				if len(words) > 1 {
					break
				}
				if len(letters) == 2 {
					break
				}
			}
		}
		if len(letters) >= 2 {
			break
		}
	}
	return string(letters)
}
