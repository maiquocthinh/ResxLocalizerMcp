package service

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"resxlocalizer/internal/models"
	"resxlocalizer/internal/resx"
	"resxlocalizer/internal/text"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

var wsRegex = regexp.MustCompile(`\s+`)

func NormalizeWhitespace(input string) string {
	return wsRegex.ReplaceAllString(strings.TrimSpace(input), " ")
}

func (s *Service) FindByValue(
	resxFilePaths []string,
	query string,
	ignoreCase bool,
	normalizeWhitespace bool,
) (*models.ResxFindByValueResult, error) {
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}

	normalizedQuery := query
	if normalizeWhitespace {
		normalizedQuery = NormalizeWhitespace(query)
	}

	var matches []models.ResxValueMatch

	for _, fp := range resxFilePaths {
		if strings.TrimSpace(fp) == "" {
			continue
		}
		if err := resx.EnsureResxPath(fp); err != nil {
			return nil, err
		}

		entries, err := resx.GetDataElements(fp)
		if err != nil {
			return nil, err
		}

		absPath, _ := filepath.Abs(fp)

		for _, entry := range entries {
			if strings.TrimSpace(entry.Name) == "" {
				continue
			}

			isExact := false
			isNormalized := false

			if ignoreCase {
				isExact = strings.EqualFold(entry.Value, query)
				if normalizeWhitespace {
					isNormalized = strings.EqualFold(NormalizeWhitespace(entry.Value), normalizedQuery)
				}
			} else {
				isExact = entry.Value == query
				if normalizeWhitespace {
					isNormalized = NormalizeWhitespace(entry.Value) == normalizedQuery
				}
			}

			if !isExact && !isNormalized {
				continue
			}

			var comment string
			if strings.TrimSpace(entry.Comment) != "" {
				comment = entry.Comment
			}

			matches = append(matches, models.ResxValueMatch{
				ResxFilePath:      absPath,
				Name:              entry.Name,
				Value:             entry.Value,
				Comment:           comment,
				IsExactMatch:      isExact,
				IsNormalizedMatch: isNormalized,
			})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		// exact desc → normalized desc → name asc
		if matches[i].IsExactMatch != matches[j].IsExactMatch {
			return matches[i].IsExactMatch
		}
		if matches[i].IsNormalizedMatch != matches[j].IsNormalizedMatch {
			return matches[i].IsNormalizedMatch
		}
		return matches[i].Name < matches[j].Name
	})

	return &models.ResxFindByValueResult{
		Query:           query,
		NormalizedQuery: normalizedQuery,
		Matches:         matches,
	}, nil
}

func (s *Service) AllocateKeys(
	resxFilePath, startKey string, values []string, prefix string,
) (*models.ResxAllocateKeysResult, error) {
	if err := resx.EnsureResxPath(resxFilePath); err != nil {
		return nil, err
	}
	if strings.TrimSpace(startKey) == "" {
		return nil, fmt.Errorf("startKey must not be empty")
	}
	if strings.TrimSpace(prefix) == "" {
		return nil, fmt.Errorf("prefix must not be empty")
	}

	startNumber, err := resx.ParseKey(startKey, prefix)
	if err != nil {
		return nil, err
	}

	existingKeys, existingMax, err := resx.GetExistingKeys(resxFilePath, prefix)
	if err != nil {
		return nil, err
	}

	var allocations []models.ResxAllocatedKey
	current := startNumber

	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		for existingKeys[current] {
			current++
		}
		allocations = append(allocations, models.ResxAllocatedKey{
			Value: value,
			Key:   prefix + strconv.Itoa(current),
		})
		existingKeys[current] = true
		current++
	}

	absPath, _ := filepath.Abs(resxFilePath)

	return &models.ResxAllocateKeysResult{
		ResxFilePath:          absPath,
		Prefix:                prefix,
		StartKey:              startKey,
		NextAvailableKey:      prefix + strconv.Itoa(current),
		ExistingMaxNumericKey: existingMax,
		Allocations:           allocations,
	}, nil
}

func (s *Service) UpsertEntriesPreserveFormat(
	resxFilePath string, entries []models.ResxEntryInput, dryRun, createBackup bool,
) (*models.ResxUpsertEntriesResult, error) {
	if err := resx.EnsureResxPath(resxFilePath); err != nil {
		return nil, err
	}

	// dedup by Name, last wins
	dedup := make(map[string]models.ResxEntryInput)
	order := make([]string, 0)
	for _, e := range entries {
		if _, ok := dedup[e.Name]; ok {
			dedup[e.Name] = e
			continue
		}
		dedup[e.Name] = e
		order = append(order, e.Name)
	}
	inputEntries := make([]models.ResxEntryInput, 0, len(order))
	for _, name := range order {
		inputEntries = append(inputEntries, dedup[name])
	}

	if len(inputEntries) == 0 {
		return nil, fmt.Errorf("at least one entry is required")
	}

	originalBytes, err := os.ReadFile(resxFilePath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", resxFilePath, err)
	}
	hasBom := text.HasBOM(originalBytes)
	originalText := text.DecodeUTF8(originalBytes)
	newline := text.Detect(originalText)

	parsedBlocks := resx.ParseBlocks(originalText)
	blockMap := make(map[string]resx.ResxDataBlock)
	for _, b := range parsedBlocks {
		blockMap[b.Name] = b
	}

	// semantic map: parse via XML
	xmlEntries, err := resx.GetDataElements(resxFilePath)
	if err != nil {
		return nil, fmt.Errorf("parse xml %s: %w", resxFilePath, err)
	}
	semanticMap := make(map[string]struct {
		Value   string
		Comment *string
	})
	for _, e := range xmlEntries {
		if strings.TrimSpace(e.Name) == "" {
			continue
		}
		var nc *string
		if strings.TrimSpace(e.Comment) != "" {
			t := strings.TrimSpace(e.Comment)
			nc = &t
		}
		semanticMap[e.Name] = struct {
			Value   string
			Comment *string
		}{
			Value:   e.Value,
			Comment: nc,
		}
	}

	var (
		insertedKeys  []string
		updatedKeys   []string
		unchangedKeys []string
		replacements  []resx.Replacement
		newBlocks     []string
		defaultIndent = "  "
	)
	if len(parsedBlocks) > 0 {
		defaultIndent = parsedBlocks[len(parsedBlocks)-1].Indent
	}

	for _, entry := range inputEntries {
		if strings.TrimSpace(entry.Name) == "" {
			return nil, fmt.Errorf("entry name cannot be empty")
		}

		normalizedComment := resx.NormalizeOptionalText(entry.Comment)

		if existing, ok := semanticMap[entry.Name]; ok {
			valueSame := existing.Value == entry.Value
			commentSame := (existing.Comment == nil && normalizedComment == nil) ||
				(existing.Comment != nil && normalizedComment != nil && *existing.Comment == *normalizedComment)
			if valueSame && commentSame {
				unchangedKeys = append(unchangedKeys, entry.Name)
				continue
			}
		}

		if block, ok := blockMap[entry.Name]; ok {
			replacement := resx.RenderDataBlock(entry, block.Indent, newline)
			replacements = append(replacements, resx.Replacement{
				Start:   block.Start,
				Length:  block.Length,
				Content: replacement,
			})
			updatedKeys = append(updatedKeys, entry.Name)
		} else {
			newBlocks = append(newBlocks, resx.RenderDataBlock(entry, defaultIndent, newline))
			insertedKeys = append(insertedKeys, entry.Name)
		}
	}

	updatedText := resx.ApplyReplacements(originalText, replacements)
	if len(newBlocks) > 0 {
		rootIdx := strings.LastIndex(updatedText, "</root>")
		if rootIdx < 0 {
			return nil, fmt.Errorf("could not find </root> in '%s'", resxFilePath)
		}
		insert := strings.Join(newBlocks, "")
		updatedText = updatedText[:rootIdx] + insert + updatedText[rootIdx:]
	}

	changed := originalText != updatedText
	if changed && !dryRun {
		if createBackup {
			src := resxFilePath
			dst := resxFilePath + ".bak"
			data, err := os.ReadFile(src)
			if err == nil {
				_ = os.WriteFile(dst, data, 0644)
			}
		}
		if err := text.WriteUTF8(resxFilePath, updatedText, hasBom); err != nil {
			return nil, fmt.Errorf("write %s: %w", resxFilePath, err)
		}
	}

	absPath, _ := filepath.Abs(resxFilePath)
	preview := resx.BuildPreview(newBlocks, updatedKeys, newline)

	return &models.ResxUpsertEntriesResult{
		ResxFilePath:  absPath,
		DryRun:        dryRun,
		Changed:       changed,
		InsertedKeys:  insertedKeys,
		UpdatedKeys:   updatedKeys,
		UnchangedKeys: unchangedKeys,
		Preview:       preview,
	}, nil
}

func (s *Service) RegenerateDesigner(
	resxFilePath, designerFilePath, baseName, generatedCodeNamespace string,
	resourcesNamespace *string, newlineMode, bomMode string,
	publicClass, dryRun, createBackup bool,
) (*models.ResxRegenerateDesignerResult, error) {
	if err := resx.EnsureResxPath(resxFilePath); err != nil {
		return nil, err
	}
	if err := resx.EnsureDesignerPath(designerFilePath); err != nil {
		return nil, err
	}

	if baseName == "" {
		baseName = strings.TrimSuffix(filepath.Base(resxFilePath), ".resx")
	}

	// Read existing designer file if it exists
	var existingText string
	var existingBytes []byte
	existingFileExists := false
	if data, err := os.ReadFile(designerFilePath); err == nil {
		existingBytes = data
		existingText = text.DecodeUTF8(data)
		existingFileExists = true
	}

	// Resolve namespace
	ns := generatedCodeNamespace
	if ns == "" && existingFileExists {
		if extracted, ok := resx.ExtractNamespace(existingText); ok {
			ns = extracted
		}
	}
	if ns == "" {
		ns = "Resources"
	}

	// Generate designer content
	generatedText, unmatchable, err := resx.GenerateDesigner(resxFilePath, baseName, ns, "", publicClass)
	if err != nil {
		return nil, fmt.Errorf("generate designer: %w", err)
	}

	// Resolve newline
	resolvedNL := resx.ResolveNewline(newlineMode, existingText)

	// Normalize generated text to target newline
	normalizedGenerated := text.Normalize(generatedText, resolvedNL.Value)

	// Attempt merge
	finalText := normalizedGenerated
	if existingFileExists {
		mergedText, ok := resx.TryMergeDesignerIntoExisting(existingText, normalizedGenerated, resolvedNL.Value)
		if ok {
			finalText = mergedText
		}
	}

	// Resolve BOM
	resolvedBom := resx.ResolveBOM(bomMode, existingBytes)

	// Determine if changed
	changed := true
	if existingFileExists {
		normalizedExisting := text.Normalize(existingText, resolvedNL.Value)
		changed = normalizedExisting != finalText
	}

	// Write if changed and not dry run
	if changed && !dryRun {
		if createBackup && existingFileExists {
			src := designerFilePath
			dst := designerFilePath + ".bak"
			data, err := os.ReadFile(src)
			if err == nil {
				_ = os.WriteFile(dst, data, 0644)
			}
		}
		if err := text.WriteUTF8(designerFilePath, finalText, resolvedBom.WithBOM); err != nil {
			return nil, fmt.Errorf("write %s: %w", designerFilePath, err)
		}
	}

	absResxPath, _ := filepath.Abs(resxFilePath)
	absDesignerPath, _ := filepath.Abs(designerFilePath)
	className, _ := resx.ExtractClassName(finalText)

	return &models.ResxRegenerateDesignerResult{
		ResxFilePath:            absResxPath,
		DesignerFilePath:        absDesignerPath,
		BaseName:                baseName,
		GeneratedCodeNamespace:  ns,
		ResourcesNamespace:      resourcesNamespace,
		GeneratedClassName:      className,
		AppliedNewlineMode:      resolvedNL.Mode,
		EffectiveNewline:        resolvedNL.Value,
		AppliedBomMode:          resolvedBom.Mode,
		WritesUtf8Bom:           resolvedBom.WithBOM,
		DryRun:                  dryRun,
		Changed:                 changed,
		UnmatchableResourceNames: unmatchable,
	}, nil
}
