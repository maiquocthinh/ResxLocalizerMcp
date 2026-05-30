package resx

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"resxlocalizer/internal/models"
	"resxlocalizer/internal/text"
)

type Replacement struct {
	Start   int
	Length  int
	Content string
}

type ResxDataBlock struct {
	Name   string
	Indent string
	Start  int
	Length int
}

func ParseBlocks(text string) []ResxDataBlock {
	var blocks []ResxDataBlock
	lines := strings.Split(text, "\n")
	pos := 0

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		lineLen := len(line)
		// handle \r\n case
		if strings.HasSuffix(line, "\r") {
			lineLen++ // account for \r
		}

		trimmed := strings.TrimLeft(line, " \t")
		if !strings.HasPrefix(trimmed, "<data ") && !strings.HasPrefix(trimmed, "<data>") {
			pos += lineLen + 1 // +1 for \n
			continue
		}

		indent := line[:len(line)-len(trimmed)]
		name := extractDataName(trimmed)
		blockStart := pos
		blockLen := len(line)

		// find closing </data>
		found := false
		for j := i + 1; j < len(lines); j++ {
			closingLine := lines[j]
			closingLen := len(closingLine)
			if strings.HasSuffix(closingLine, "\r") {
				closingLen++
			}
			closingTrimmed := strings.TrimLeft(closingLine, " \t")
			if closingTrimmed == "</data>" || closingTrimmed == "</data>\r" {
				blockLen = (pos + closingLen + 1) - blockStart
				i = j
				found = true
				break
			}
			blockLen += closingLen + 1
		}

		if found && name != "" {
			blocks = append(blocks, ResxDataBlock{
				Name:   name,
				Indent: indent,
				Start:  blockStart,
				Length: blockLen,
			})
		}

		pos += lineLen + 1
	}

	return blocks
}

func extractDataName(line string) string {
	// parse <data name="xxx" ...>
	idx := strings.Index(line, `name="`)
	if idx < 0 {
		return ""
	}
	idx += 6 // len(name=")
	end := strings.IndexByte(line[idx:], '"')
	if end < 0 {
		return ""
	}
	return line[idx : idx+end]
}

func RenderDataBlock(entry models.ResxEntryInput, indent, newline string) string {
	var b strings.Builder
	b.WriteString(indent)
	b.WriteString(`<data name="`)
	b.WriteString(text.EscapeAttr(entry.Name))
	b.WriteString(`" xml:space="preserve">`)
	b.WriteString(newline)

	b.WriteString(indent)
	b.WriteString("  <value>")
	b.WriteString(text.EscapeElem(entry.Value))
	b.WriteString("</value>")
	b.WriteString(newline)

	if entry.Comment != nil {
		normalized := strings.TrimSpace(*entry.Comment)
		if normalized != "" {
			b.WriteString(indent)
			b.WriteString("  <comment>")
			b.WriteString(text.EscapeElem(normalized))
			b.WriteString("</comment>")
			b.WriteString(newline)
		}
	}

	b.WriteString(indent)
	b.WriteString("</data>")
	b.WriteString(newline)

	return b.String()
}

func ApplyReplacements(text string, replacements []Replacement) string {
	if len(replacements) == 0 {
		return text
	}

	sorted := make([]Replacement, len(replacements))
	copy(sorted, replacements)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Start != sorted[j].Start {
			return sorted[i].Start < sorted[j].Start
		}
		return sorted[i].Length < sorted[j].Length
	})

	var b strings.Builder
	b.Grow(len(text))
	pos := 0
	for _, r := range sorted {
		if r.Start > pos {
			b.WriteString(text[pos:r.Start])
		}
		b.WriteString(r.Content)
		pos = r.Start + r.Length
	}
	if pos < len(text) {
		b.WriteString(text[pos:])
	}
	return b.String()
}

func BuildPreview(newBlocks []string, updatedKeys []string, newline string) string {
	var b strings.Builder
	if len(newBlocks) > 0 {
		b.WriteString("Inserted blocks:")
		b.WriteString(newline)
		for _, block := range newBlocks {
			b.WriteString(block)
		}
	}

	if len(updatedKeys) > 0 {
		if b.Len() > 0 {
			b.WriteString(newline)
		}
		b.WriteString("Updated keys: ")
		b.WriteString(strings.Join(updatedKeys, ", "))
	}

	return b.String()
}

func NormalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func EnsureResxPath(path string) error {
	if !strings.HasSuffix(strings.ToLower(path), ".resx") {
		return fmt.Errorf("'%s' is not a .resx file", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("file '%s' does not exist", path)
	}
	if info.IsDir() {
		return fmt.Errorf("'%s' is a directory", path)
	}
	return nil
}

func EnsureDesignerPath(path string) error {
	if !strings.HasSuffix(strings.ToLower(path), ".cs") {
		return fmt.Errorf("'%s' is not a .cs file", path)
	}
	return nil
}
