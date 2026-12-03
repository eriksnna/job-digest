package jobs

import "strings"

// containsWord reports whether word appears in text as a whole word,
// ignoring upper and lower case. "java" matches "Java Developer"
// but not "JavaScript Developer".
func containsWord(text, word string) bool {
	text = strings.ToLower(text)
	word = strings.ToLower(word)

	start := 0
	for {
		i := strings.Index(text[start:], word)
		if i == -1 {
			return false
		}
		i += start
		end := i + len(word)

		if !isLetterOrDigit(text, i-1) && !isLetterOrDigit(text, end) {
			return true
		}
		start = i + 1
	}
}

// isLetterOrDigit reports whether the byte at position i is a-z or 0-9
// positions outside the text count as "no"
func isLetterOrDigit(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return false
	}
	c := text[i]
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}
