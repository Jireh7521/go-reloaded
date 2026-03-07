package main

func splitText(text string) []string {
	var tokens []string
	word := ""

	for i := 0; i < len(text); i++ {
		c := text[i]

		if isLetter(c) || isDigit(c) {
			word += string(c)
			continue
		}

		if word != "" {
			tokens = append(tokens, word)
			word = ""
		}

		if !isSpace(c) {
			tokens = append(tokens, string(c))
		}
	}

	if word != "" {
		tokens = append(tokens, word)
	}

	return tokens
}

func joinTokens(tokens []string) string {

	result := ""

	for i, t := range tokens {

		if isPunctuation(t) {
			result += t
			continue
		}

		if isQuote(t) {

			if i > 0 && !isPunctuation(tokens[i-1]) && !isQuote(tokens[i-1]) {
				result += " "
			}

			result += t
			continue
		}

		if i > 0 && !isQuote(tokens[i-1]) {
			result += " "
		}

		result += t
	}

	return result
}
