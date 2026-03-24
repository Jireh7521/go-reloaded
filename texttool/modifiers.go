package main

import (
	"strconv"
	"strings"
)

func modifyTokens(tokens []string) []string {
	var result []string

	for i := 0; i < len(tokens); i++ {
		t := tokens[i]

		if t == "(" && i+2 < len(tokens) {

			cmd := tokens[i+1]

			// (cmd)
			if tokens[i+2] == ")" {

				switch cmd {
				case "bin":
					result = convertNumber(result, 2)
				case "hex":
					result = convertNumber(result, 16)
				default:
					result = applyModifier(result, cmd, 1)
				}

				i += 2
				continue
			}

			// (cmd, n)
			if i+4 < len(tokens) &&
				tokens[i+2] == "," &&
				tokens[i+4] == ")" {

				n, err := strconv.Atoi(tokens[i+3])
				if err == nil {
					result = applyModifier(result, cmd, n)
				}

				i += 4
				continue
			}
		}

		// ✅ ALWAYS KEEP TOKEN if not consumed
		result = append(result, t)
	}

	return result
}

func applyModifier(tokens []string, cmd string, n int) []string {
	count := 0

	for i := len(tokens) - 1; i >= 0 && count < n; i-- {
		if !isWord(tokens[i]) {
			continue
		}

		switch cmd {
		case "cap":
			tokens[i] = capitalize(tokens[i])
		case "up":
			tokens[i] = strings.ToUpper(tokens[i])
		case "low":
			tokens[i] = strings.ToLower(tokens[i])
		}

		count++
	}

	return tokens
}

func convertNumber(tokens []string, base int) []string {
	if len(tokens) == 0 {
		return tokens
	}

	last := tokens[len(tokens)-1]
	val, err := strconv.ParseInt(last, base, 64)

	if err == nil {
		tokens[len(tokens)-1] = strconv.Itoa(int(val))
	}

	return tokens
}

func fixA(tokens []string) []string {
	for i := 0; i < len(tokens)-1; i++ {
		if strings.ToLower(tokens[i]) == "a" && isWord(tokens[i+1]) {
			first := strings.ToLower(tokens[i+1][:1])

			if strings.Contains("aeiou", first) {
				tokens[i] = "an"
			}
		}
	}
	return tokens
}
