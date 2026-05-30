package text

import "strings"

func Detect(text string) string {
	if strings.Contains(text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func Normalize(text, newline string) string {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\n", newline)
	return normalized
}

func Describe(newline string) string {
	if newline == "\r\n" {
		return "CRLF"
	}
	return "LF"
}
