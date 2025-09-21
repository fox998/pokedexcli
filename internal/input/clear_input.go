package input

import "strings"

func CleanInput(input string) []string {
	var cleaned []string
	trimed := strings.TrimSpace(input)
	lower := strings.ToLower(trimed)
	for _, word := range strings.Fields(lower) {
		cleaned = append(cleaned, word)
	}
	return cleaned
}
