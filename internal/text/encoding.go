package text

import (
	"os"
	"strings"
)

var bomPrefix = []byte{0xEF, 0xBB, 0xBF}

func HasBOM(data []byte) bool {
	return len(data) >= 3 &&
		data[0] == 0xEF &&
		data[1] == 0xBB &&
		data[2] == 0xBF
}

func StripBOM(data []byte) []byte {
	if HasBOM(data) {
		return data[3:]
	}
	return data
}

func DecodeUTF8(data []byte) string {
	trimmed := StripBOM(data)
	return string(trimmed)
}

func WriteUTF8(path, content string, withBOM bool) error {
	var builder strings.Builder
	if withBOM {
		builder.Write(bomPrefix)
	}
	builder.WriteString(content)
	return os.WriteFile(path, []byte(builder.String()), 0644)
}
