package models

type ResxValueMatch struct {
	ResxFilePath     string `json:"resxFilePath"`
	Name             string `json:"name"`
	Value            string `json:"value"`
	Comment          string `json:"comment,omitempty"`
	IsExactMatch     bool   `json:"isExactMatch"`
	IsNormalizedMatch bool  `json:"isNormalizedMatch"`
}

type ResxFindByValueResult struct {
	Query          string           `json:"query"`
	NormalizedQuery string          `json:"normalizedQuery"`
	Matches        []ResxValueMatch `json:"matches"`
}

type ResxAllocatedKey struct {
	Value string `json:"value"`
	Key   string `json:"key"`
}

type ResxAllocateKeysResult struct {
	ResxFilePath        string             `json:"resxFilePath"`
	Prefix              string             `json:"prefix"`
	StartKey            string             `json:"startKey"`
	NextAvailableKey    string             `json:"nextAvailableKey"`
	ExistingMaxNumericKey int             `json:"existingMaxNumericKey"`
	Allocations         []ResxAllocatedKey `json:"allocations"`
}

type ResxEntryInput struct {
	Name    string  `json:"name"`
	Value   string  `json:"value"`
	Comment *string `json:"comment,omitempty"`
}

type ResxUpsertEntriesResult struct {
	ResxFilePath  string   `json:"resxFilePath"`
	DryRun        bool     `json:"dryRun"`
	Changed       bool     `json:"changed"`
	InsertedKeys  []string `json:"insertedKeys"`
	UpdatedKeys   []string `json:"updatedKeys"`
	UnchangedKeys []string `json:"unchangedKeys"`
	Preview       string   `json:"preview"`
}

type ResxRegenerateDesignerResult struct {
	ResxFilePath            string   `json:"resxFilePath"`
	DesignerFilePath        string   `json:"designerFilePath"`
	BaseName                string   `json:"baseName"`
	GeneratedCodeNamespace  string   `json:"generatedCodeNamespace"`
	ResourcesNamespace      *string  `json:"resourcesNamespace,omitempty"`
	GeneratedClassName      string   `json:"generatedClassName"`
	AppliedNewlineMode      string   `json:"appliedNewlineMode"`
	EffectiveNewline        string   `json:"effectiveNewline"`
	AppliedBomMode          string   `json:"appliedBomMode"`
	WritesUtf8Bom           bool     `json:"writesUtf8Bom"`
	DryRun                  bool     `json:"dryRun"`
	Changed                 bool     `json:"changed"`
	UnmatchableResourceNames []string `json:"unmatchableResourceNames"`
}
