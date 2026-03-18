package main

import "strings"

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\t'
}

func isWord(s string) bool {

	for i := 0; i < len(s); i++ {

		if isLetter(s[i]) {
			return true
		}
	}

	return false
}

func isPunctuation(s string) bool {
	return strings.Contains(".,!?;:", s)
}

func isQuote(s string) bool {
	return s == `"` || s == `'`
}

func capitalize(s string) string {

	if len(s) == 0 {
		return s
	}

	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}
