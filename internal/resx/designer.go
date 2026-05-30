package resx

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"resxlocalizer/internal/text"
)

var (
	reNamespace       = regexp.MustCompile(`namespace\s+([A-Za-z0-9_.]+)`)
	reClassDecl       = regexp.MustCompile(`(?:public|internal)\s+class\s+([A-Za-z0-9_]+)`)
	reAccessibility   = regexp.MustCompile(`(public|internal)\s+class\s+[A-Za-z0-9_]+`)
	reBaseName        = regexp.MustCompile(`new\s+global::System\.Resources\.ResourceManager\("([^"]+)"`)
	reMemberHeader    = regexp.MustCompile(`(public|internal)\s+static\s+string\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)
	reReturnLine      = regexp.MustCompile(`return ResourceManager\.GetString\("([^"]*)",\s*resourceCulture\);`)
	reNonIdentifier   = regexp.MustCompile(`[^A-Za-z0-9_]`)
)

type designerBlock struct {
	Key                 string
	PropertyName        string
	Accessibility       string
	SummaryLines        []string
	Indent              string
	GetterIndent        string
	ReturnIndent        string
	CloseGetterIndent   string
	ClosePropertyIndent string
	Start               int
	Length              int
	Text                string
}

type designerStyle struct {
	MemberIndent           string
	GetterIndent           string
	ReturnIndent           string
	CloseGetterIndent      string
	ClosePropertyIndent    string
	SummaryCommentPadding  string
	InterBlockSeparator    string
}

type resolvedNewline struct {
	Mode  string
	Value string
}

type resolvedBOM struct {
	Mode    string
	WithBOM bool
}

func ExtractNamespace(source string) (string, bool) {
	matches := reNamespace.FindStringSubmatch(source)
	if len(matches) > 1 {
		return matches[1], true
	}
	return "", false
}

func ExtractClassName(source string) (string, bool) {
	matches := reClassDecl.FindStringSubmatch(source)
	if len(matches) > 1 {
		return matches[1], true
	}
	return "", false
}

func ExtractAccessibility(source string) (string, bool) {
	matches := reAccessibility.FindStringSubmatch(source)
	if len(matches) > 1 {
		return matches[1], true
	}
	return "", false
}

func ExtractBaseName(source string) (string, bool) {
	matches := reBaseName.FindStringSubmatch(source)
	if len(matches) > 1 {
		return matches[1], true
	}
	return "", false
}

func ParseDesignerBlocks(text string) []designerBlock {
	var blocks []designerBlock
	textLen := len(text)
	pos := 0

	state := "idle"
	var block designerBlock
	var summaryLines []string
	blockStart := 0

	resetToSummary := func(line, trimmed string) {
		state = "in_summary"
		summaryLines = nil
		blockStart = pos
		indent := line[:len(line)-len(trimmed)]
		block = designerBlock{Indent: indent}
	}

	for pos < textLen {
		eol := pos
		for eol < textLen && text[eol] != '\n' {
			eol++
		}
		line := text[pos:eol]
		lineEndPos := eol + 1
		if eol >= textLen || text[eol] != '\n' {
			lineEndPos = eol
		}

		isSummaryOpen := false
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "/// <summary>" || trimmed == "/// <summary>\r" {
			isSummaryOpen = true
		}

		switch state {
		case "idle":
			if isSummaryOpen {
				indent := line[:len(line)-len(trimmed)]
				state = "in_summary"
				summaryLines = nil
				blockStart = pos
				block = designerBlock{Indent: indent}
			}

		case "in_summary":
			if trimmed == "/// </summary>" || trimmed == "/// </summary>\r" {
				state = "in_member_header"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			} else if strings.HasPrefix(trimmed, "///") {
				summaryLines = append(summaryLines, trimmed[3:])
			}

		case "in_member_header":
			matches := reMemberHeader.FindStringSubmatch(trimmed)
			if len(matches) > 2 {
				block.Accessibility = matches[1]
				block.PropertyName = matches[2]
				state = "in_getter"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			}

		case "in_getter":
			if trimmed == "get {" || trimmed == "get {\r" {
				block.GetterIndent = line[:len(line)-len(trimmed)]
				state = "in_return"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			}

		case "in_return":
			matches := reReturnLine.FindStringSubmatch(trimmed)
			if len(matches) > 1 {
				block.Key = matches[1]
				block.ReturnIndent = line[:len(line)-len(trimmed)]
				state = "in_close_getter"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			}

		case "in_close_getter":
			if trimmed == "}" || trimmed == "}\r" {
				block.CloseGetterIndent = line[:len(line)-len(trimmed)]
				state = "in_close_property"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			}

		case "in_close_property":
			if trimmed == "}" || trimmed == "}\r" {
				block.ClosePropertyIndent = line[:len(line)-len(trimmed)]
				block.Start = blockStart
				block.SummaryLines = summaryLines
				block.Text = text[blockStart:lineEndPos]
				block.Length = lineEndPos - block.Start
				blocks = append(blocks, block)
				state = "idle"
			} else if isSummaryOpen {
				resetToSummary(line, trimmed)
			}
		}

		pos = lineEndPos
	}

	return blocks
}

func DetectSummaryCommentPadding(blockText string, indent string) string {
	lines := strings.Split(blockText, "\n")
	foundSummary := false
	for _, line := range lines {
		trimmed := strings.TrimRight(line, "\r")
		if strings.HasPrefix(trimmed, indent+"/// <summary>") {
			foundSummary = true
			continue
		}
		if foundSummary {
			if strings.HasPrefix(trimmed, indent+"/// </summary>") {
				break
			}
			if strings.HasPrefix(trimmed, indent+"///") {
				after := trimmed[len(indent+"///"):]
				padding := ""
				for _, ch := range after {
					if ch == ' ' {
						padding += " "
					} else {
						break
					}
				}
				return padding
			}
		}
	}
	return "   "
}

func InferDesignerStyle(text string, blocks []designerBlock, newline string) designerStyle {
	if len(blocks) == 0 {
		return designerStyle{
			MemberIndent:           "        ",
			GetterIndent:           "            ",
			ReturnIndent:           "                ",
			CloseGetterIndent:      "            ",
			ClosePropertyIndent:    "        ",
			SummaryCommentPadding:  "   ",
			InterBlockSeparator:    newline + "        " + newline,
		}
	}

	template := blocks[0]
	padding := DetectSummaryCommentPadding(template.Text, template.Indent)

	sep := newline + template.Indent + newline
	if len(blocks) > 1 {
		betweenStart := blocks[0].Start + blocks[0].Length
		betweenEnd := blocks[1].Start
		if betweenEnd > betweenStart && betweenEnd <= len(text) {
			between := text[betweenStart:betweenEnd]
			if between != "" {
				sep = between
			}
		}
	}

	return designerStyle{
		MemberIndent:           template.Indent,
		GetterIndent:           template.GetterIndent,
		ReturnIndent:           template.ReturnIndent,
		CloseGetterIndent:      template.CloseGetterIndent,
		ClosePropertyIndent:    template.ClosePropertyIndent,
		SummaryCommentPadding:  padding,
		InterBlockSeparator:    sep,
	}
}

func sanitizePropertyName(key string) string {
	return reNonIdentifier.ReplaceAllString(key, "_")
}

func generateHeader(ns, className string, publicClass bool) string {
	access := "internal"
	if publicClass {
		access = "public"
	}
	var b strings.Builder
	b.WriteString("//------------------------------------------------------------------------------\r\n")
	b.WriteString("// <auto-generated>\r\n")
	b.WriteString("//     This code was generated by a tool.\r\n")
	b.WriteString("//\r\n")
	b.WriteString("//     Changes to this file may cause incorrect behavior and will be lost if\r\n")
	b.WriteString("//     the code is regenerated.\r\n")
	b.WriteString("// </auto-generated>\r\n")
	b.WriteString("//------------------------------------------------------------------------------\r\n")
	b.WriteString("\r\n")
	b.WriteString(fmt.Sprintf("namespace %s {\r\n", ns))
	b.WriteString("    using System;\r\n")
	b.WriteString("    \r\n")
	b.WriteString("    \r\n")
	b.WriteString("    /// <summary>\r\n")
	b.WriteString("    ///   A strongly-typed resource class, for looking up localized strings, etc.\r\n")
	b.WriteString("    /// </summary>\r\n")
	b.WriteString("    [global::System.CodeDom.Compiler.GeneratedCodeAttribute(\"System.Resources.Tools.StronglyTypedResourceBuilder\", \"17.0.0.0\")]\r\n")
	b.WriteString("    [global::System.Diagnostics.DebuggerNonUserCodeAttribute()]\r\n")
	b.WriteString("    [global::System.Runtime.CompilerServices.CompilerGeneratedAttribute()]\r\n")
	b.WriteString("    [global::Microsoft.VisualStudio.Editors.SettingsDesigner.SettingsSingleFileGeneratorAttribute(\"11.0.0.0\")]\r\n")
	b.WriteString(fmt.Sprintf("    %s class %s {\r\n", access, className))
	return b.String()
}

func generateFields() string {
	return "        \r\n" +
		"        private static global::System.Resources.ResourceManager resourceMan;\r\n" +
		"        \r\n" +
		"        private static global::System.Globalization.CultureInfo resourceCulture;\r\n"
}

func generateConstructor(className string, publicClass bool) string {
	var b strings.Builder
	b.WriteString("        \r\n")
	b.WriteString("        [global::System.Diagnostics.CodeAnalysis.SuppressMessageAttribute(\"Microsoft.Performance\", \"CA1811:AvoidUncalledPrivateCode\")]\r\n")
	b.WriteString(fmt.Sprintf("        internal %s() {\r\n", className))
	b.WriteString("        }\r\n")
	return b.String()
}

func generateResourceManagerProperty(baseName, className string) string {
	var b strings.Builder
	b.WriteString("        \r\n")
	b.WriteString("        /// <summary>\r\n")
	b.WriteString("        ///   Returns the cached ResourceManager instance used by this class.\r\n")
	b.WriteString("        /// </summary>\r\n")
	b.WriteString("        [global::System.ComponentModel.EditorBrowsableAttribute(global::System.ComponentModel.EditorBrowsableState.Advanced)]\r\n")
	b.WriteString("        internal static global::System.Resources.ResourceManager ResourceManager {\r\n")
	b.WriteString("            get {\r\n")
	b.WriteString("                if (object.ReferenceEquals(resourceMan, null)) {\r\n")
	b.WriteString(fmt.Sprintf("                    global::System.Resources.ResourceManager temp = new global::System.Resources.ResourceManager(\"%s\", typeof(%s).Assembly);\r\n", baseName, className))
	b.WriteString("                    resourceMan = temp;\r\n")
	b.WriteString("                }\r\n")
	b.WriteString("                return resourceMan;\r\n")
	b.WriteString("            }\r\n")
	b.WriteString("        }\r\n")
	return b.String()
}

func generateCultureProperty() string {
	return "        \r\n" +
		"        /// <summary>\r\n" +
		"        ///   Overrides the current thread's CurrentUICulture property for all\r\n" +
		"        ///   resource lookups using this strongly typed resource class.\r\n" +
		"        /// </summary>\r\n" +
		"        [global::System.ComponentModel.EditorBrowsableAttribute(global::System.ComponentModel.EditorBrowsableState.Advanced)]\r\n" +
		"        internal static global::System.Globalization.CultureInfo Culture {\r\n" +
		"            get {\r\n" +
		"                return resourceCulture;\r\n" +
		"            }\r\n" +
		"            set {\r\n" +
		"                resourceCulture = value;\r\n" +
		"            }\r\n" +
		"        }\r\n"
}

func generatePropertyBlock(key, value string, publicClass bool) string {
	access := "internal"
	if publicClass {
		access = "public"
	}
	propName := sanitizePropertyName(key)
	summary := value
	if summary == "" {
		summary = key
	}

	var b strings.Builder
	b.WriteString("        \r\n")
	b.WriteString("        /// <summary>\r\n")
	b.WriteString(fmt.Sprintf("        ///   %s\r\n", summary))
	b.WriteString("        /// </summary>\r\n")
	b.WriteString(fmt.Sprintf("        %s static string %s {\r\n", access, propName))
	b.WriteString("            get {\r\n")
	b.WriteString(fmt.Sprintf("                return ResourceManager.GetString(\"%s\", resourceCulture);\r\n", key))
	b.WriteString("            }\r\n")
	b.WriteString("        }\r\n")
	return b.String()
}

func generateFooter() string {
	return "    }\r\n}\r\n"
}

func GenerateDesigner(resxPath, baseName, ns, resourcesNamespace string, publicClass bool) (string, []string, error) {
	entries, err := GetDataElements(resxPath)
	if err != nil {
		return "", nil, err
	}

	if baseName == "" {
		baseName = strings.TrimSuffix(filepath.Base(resxPath), ".resx")
	}
	if ns == "" {
		ns = "Resources"
	}

	className := sanitizePropertyName(baseName)

	var b strings.Builder
	b.WriteString(generateHeader(ns, className, publicClass))
	b.WriteString(generateFields())
	b.WriteString(generateConstructor(className, publicClass))
	b.WriteString(generateResourceManagerProperty(baseName, className))
	b.WriteString(generateCultureProperty())

	for _, entry := range entries {
		if entry.Name == "" {
			continue
		}
		b.WriteString(generatePropertyBlock(entry.Name, entry.Value, publicClass))
	}

	b.WriteString(generateFooter())

	return b.String(), nil, nil
}

func CanMergeDesignerContent(existingText, generatedText string) bool {
	ns1, ok1 := ExtractNamespace(existingText)
	ns2, ok2 := ExtractNamespace(generatedText)
	if !ok1 || !ok2 || ns1 != ns2 {
		return false
	}
	cls1, ok1 := ExtractClassName(existingText)
	cls2, ok2 := ExtractClassName(generatedText)
	if !ok1 || !ok2 || cls1 != cls2 {
		return false
	}
	acc1, ok1 := ExtractAccessibility(existingText)
	acc2, ok2 := ExtractAccessibility(generatedText)
	if !ok1 || !ok2 || acc1 != acc2 {
		return false
	}
	base1, ok1 := ExtractBaseName(existingText)
	base2, ok2 := ExtractBaseName(generatedText)
	if !ok1 || !ok2 || base1 != base2 {
		return false
	}
	return true
}

func RenderDesignerBlock(block designerBlock, style designerStyle, newline string) string {
	var b strings.Builder
	b.WriteString(style.MemberIndent)
	b.WriteString("/// <summary>")
	b.WriteString(newline)

	for _, sl := range block.SummaryLines {
		b.WriteString(style.MemberIndent)
		b.WriteString("///")
		b.WriteString(style.SummaryCommentPadding)
		b.WriteString(strings.TrimSpace(sl))
		b.WriteString(newline)
	}

	b.WriteString(style.MemberIndent)
	b.WriteString("/// </summary>")
	b.WriteString(newline)

	b.WriteString(style.MemberIndent)
	b.WriteString(block.Accessibility)
	b.WriteString(" static string ")
	b.WriteString(block.PropertyName)
	b.WriteString(" {")
	b.WriteString(newline)

	b.WriteString(style.GetterIndent)
	b.WriteString("get {")
	b.WriteString(newline)

	b.WriteString(style.ReturnIndent)
	b.WriteString(`return ResourceManager.GetString("`)
	b.WriteString(block.Key)
	b.WriteString(`", resourceCulture);`)
	b.WriteString(newline)

	b.WriteString(style.CloseGetterIndent)
	b.WriteString("}")

	b.WriteString(newline)
	b.WriteString(style.ClosePropertyIndent)
	b.WriteString("}")

	return b.String()
}

func DesignerBlockRequiresReplacement(existing, generated designerBlock) bool {
	return existing.Key != generated.Key ||
		existing.PropertyName != generated.PropertyName ||
		existing.Accessibility != generated.Accessibility
}

func FindPreviousAnchor(generatedBlocks []designerBlock, index int, existingByKey map[string]designerBlock) (designerBlock, bool) {
	for i := index - 1; i >= 0; i-- {
		if _, ok := existingByKey[generatedBlocks[i].Key]; ok {
			return generatedBlocks[i], true
		}
	}
	return designerBlock{}, false
}

func FindNextAnchor(generatedBlocks []designerBlock, index int, existingByKey map[string]designerBlock) (designerBlock, bool) {
	for i := index + 1; i < len(generatedBlocks); i++ {
		if _, ok := existingByKey[generatedBlocks[i].Key]; ok {
			return generatedBlocks[i], true
		}
	}
	return designerBlock{}, false
}

func addDesignerDeleteReplacements(existingBlocks []designerBlock, generatedKeySet map[string]bool, replacements *[]Replacement) bool {
	i := 0
	for i < len(existingBlocks) {
		if generatedKeySet[existingBlocks[i].Key] {
			i++
			continue
		}
		runStart := i
		for i < len(existingBlocks) && !generatedKeySet[existingBlocks[i].Key] {
			i++
		}
		runEnd := i - 1

		if runStart == 0 && runEnd == len(existingBlocks)-1 {
			return false
		}

		var deleteStart int
		if runStart > 0 {
			deleteStart = existingBlocks[runStart-1].Start + existingBlocks[runStart-1].Length
		} else {
			deleteStart = existingBlocks[runStart].Start
		}

		var deleteEnd int
		if runEnd < len(existingBlocks)-1 {
			deleteEnd = existingBlocks[runEnd+1].Start
		} else {
			deleteEnd = existingBlocks[runEnd].Start + existingBlocks[runEnd].Length
		}

		*replacements = append(*replacements, Replacement{
			Start:   deleteStart,
			Length:  deleteEnd - deleteStart,
			Content: "",
		})
	}
	return true
}

func NormalizeDesignerBlockSeparators(text string, interBlockSeparator string) string {
	blocks := ParseDesignerBlocks(text)
	if len(blocks) == 0 {
		return text
	}

	var b strings.Builder
	pos := 0

	for i, block := range blocks {
		if block.Start > pos {
			b.WriteString(text[pos:block.Start])
		}
		b.WriteString(block.Text)
		pos = block.Start + block.Length

		if i < len(blocks)-1 {
			b.WriteString(interBlockSeparator)
		}
	}

	if pos < len(text) {
		b.WriteString(text[pos:])
	}

	return b.String()
}

func TryMergeDesignerIntoExisting(existingText, generatedText, newline string) (string, bool) {
	if !CanMergeDesignerContent(existingText, generatedText) {
		return generatedText, false
	}

	existingBlocks := ParseDesignerBlocks(existingText)
	generatedBlocks := ParseDesignerBlocks(generatedText)

	if len(existingBlocks) == 0 || len(generatedBlocks) == 0 {
		return generatedText, false
	}

	style := InferDesignerStyle(existingText, existingBlocks, newline)

	existingByKey := make(map[string]designerBlock, len(existingBlocks))
	for _, b := range existingBlocks {
		existingByKey[b.Key] = b
	}
	generatedByKey := make(map[string]designerBlock, len(generatedBlocks))
	generatedKeySet := make(map[string]bool, len(generatedBlocks))
	for _, b := range generatedBlocks {
		generatedByKey[b.Key] = b
		generatedKeySet[b.Key] = true
	}

	var replacements []Replacement

	if !addDesignerDeleteReplacements(existingBlocks, generatedKeySet, &replacements) {
		return generatedText, false
	}

	insertAfter := make(map[int][]string)
	insertBefore := make(map[int][]string)

	for i, gb := range generatedBlocks {
		if eb, exists := existingByKey[gb.Key]; exists {
			if DesignerBlockRequiresReplacement(eb, gb) {
				rendered := RenderDesignerBlock(gb, style, newline)
				replacements = append(replacements, Replacement{
					Start:   eb.Start,
					Length:  eb.Length,
					Content: rendered,
				})
			}
		} else {
			rendered := RenderDesignerBlock(gb, style, newline)

			prev, hasPrev := FindPreviousAnchor(generatedBlocks, i, existingByKey)
			next, hasNext := FindNextAnchor(generatedBlocks, i, existingByKey)

			if hasPrev {
				anchorEnd := prev.Start + prev.Length
				insertAfter[anchorEnd] = append(insertAfter[anchorEnd], rendered)
			} else if hasNext {
				insertBefore[next.Start] = append(insertBefore[next.Start], rendered)
			} else {
				return generatedText, false
			}
		}
	}

	for pos, blocks := range insertAfter {
		content := strings.Join(blocks, style.InterBlockSeparator)
		if content != "" {
			content = style.InterBlockSeparator + content
		}
		replacements = append(replacements, Replacement{
			Start:   pos,
			Length:  0,
			Content: content,
		})
	}

	for pos, blocks := range insertBefore {
		content := strings.Join(blocks, style.InterBlockSeparator)
		if content != "" {
			content = content + style.InterBlockSeparator
		}
		replacements = append(replacements, Replacement{
			Start:   pos,
			Length:  0,
			Content: content,
		})
	}

	merged := ApplyReplacements(existingText, replacements)
	merged = NormalizeDesignerBlockSeparators(merged, style.InterBlockSeparator)
	return merged, true
}

func normalizeMode(requestedMode, envValue, fallback string) string {
	if requestedMode != "" {
		return strings.ToLower(strings.TrimSpace(requestedMode))
	}
	if envValue != "" {
		return strings.ToLower(strings.TrimSpace(envValue))
	}
	return fallback
}

func ResolveNewline(requestedMode string, existingText string) resolvedNewline {
	envValue := os.Getenv("RESXLOCALIZER_DEFAULT_NEWLINE")
	mode := normalizeMode(requestedMode, envValue, "preserve")

	switch mode {
	case "preserve":
		if existingText != "" {
			if strings.Contains(existingText, "\r\n") {
				return resolvedNewline{Mode: mode, Value: "\r\n"}
			}
			return resolvedNewline{Mode: mode, Value: "\n"}
		}
		return resolvedNewline{Mode: mode, Value: "\r\n"}
	case "crlf":
		return resolvedNewline{Mode: mode, Value: "\r\n"}
	case "lf":
		return resolvedNewline{Mode: mode, Value: "\n"}
	case "environment":
		return resolvedNewline{Mode: mode, Value: "\r\n"}
	default:
		return resolvedNewline{Mode: "preserve", Value: "\r\n"}
	}
}

func ResolveBOM(requestedMode string, existingBytes []byte) resolvedBOM {
	envValue := os.Getenv("RESXLOCALIZER_DEFAULT_BOM")
	mode := normalizeMode(requestedMode, envValue, "preserve")

	switch mode {
	case "preserve":
		if existingBytes != nil {
			return resolvedBOM{Mode: mode, WithBOM: text.HasBOM(existingBytes)}
		}
		return resolvedBOM{Mode: mode, WithBOM: false}
	case "withbom":
		return resolvedBOM{Mode: mode, WithBOM: true}
	case "withoutbom":
		return resolvedBOM{Mode: mode, WithBOM: false}
	default:
		return resolvedBOM{Mode: "preserve", WithBOM: false}
	}
}


