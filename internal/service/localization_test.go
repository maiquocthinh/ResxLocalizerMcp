package service

import (
	"os"
	"path/filepath"
	"testing"

	"resxlocalizer/internal/models"
)

	const sampleResx = `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Hello" xml:space="preserve">
    <value>Xin chào</value>
  </data>
  <data name="Goodbye" xml:space="preserve">
    <value>Tạm biệt</value>
    <comment>Farewell message</comment>
  </data>
  <data name="Home" xml:space="preserve">
    <value>Về     nhà</value>
  </data>
</root>`

const sampleWithPrefix = `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="TrL-1001" xml:space="preserve">
    <value>First</value>
  </data>
  <data name="TrL-1005" xml:space="preserve">
    <value>Second</value>
  </data>
</root>`

func writeSample(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.resx")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFindByValue_ExactMatch(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	result, err := svc.FindByValue([]string{path}, "Xin chào", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result.Matches))
	}
	if result.Matches[0].Name != "Hello" {
		t.Errorf("expected 'Hello', got '%s'", result.Matches[0].Name)
	}
	if !result.Matches[0].IsExactMatch {
		t.Error("expected exact match")
	}
}

func TestFindByValue_CaseInsensitive(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	result, err := svc.FindByValue([]string{path}, "xin chào", true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result.Matches))
	}
	if !result.Matches[0].IsExactMatch {
		t.Error("expected exact match (case insensitive)")
	}
}

func TestFindByValue_NormalizedWhitespace(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	result, err := svc.FindByValue([]string{path}, "Về nhà", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(result.Matches))
	}
	if !result.Matches[0].IsNormalizedMatch {
		t.Error("expected normalized match")
	}
}

func TestFindByValue_NoMatch(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	result, err := svc.FindByValue([]string{path}, "Nonexistent", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(result.Matches))
	}
}

func TestFindByValue_EmptyQuery(t *testing.T) {
	svc := NewService()
	result, err := svc.FindByValue([]string{}, "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Error("expected nil result for empty query")
	}
}

func TestFindByValue_SortOrder(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	// search for "Xin chào" — should find Hello
	result, err := svc.FindByValue([]string{path}, "xin chào", true, true)
	if err != nil {
		t.Fatal(err)
	}
	// exact match should come first
	for i := 1; i < len(result.Matches); i++ {
		if result.Matches[i].IsExactMatch && !result.Matches[i-1].IsExactMatch {
			t.Error("exact matches should come first")
		}
	}
}

func TestAllocateKeys_Sequential(t *testing.T) {
	path := writeSample(t, sampleWithPrefix)
	svc := NewService()

	// start at 1006 (after existing 1001, 1005)
	result, err := svc.AllocateKeys(path, "TrL-1006", []string{"A", "B"}, "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Allocations) != 2 {
		t.Fatalf("expected 2 allocations, got %d", len(result.Allocations))
	}
	if result.Allocations[0].Key != "TrL-1006" {
		t.Errorf("expected TrL-1006, got %s", result.Allocations[0].Key)
	}
	if result.Allocations[1].Key != "TrL-1007" {
		t.Errorf("expected TrL-1007, got %s", result.Allocations[1].Key)
	}
	if result.NextAvailableKey != "TrL-1008" {
		t.Errorf("expected TrL-1008, got %s", result.NextAvailableKey)
	}
}

func TestAllocateKeys_SkipExisting(t *testing.T) {
	path := writeSample(t, sampleWithPrefix)
	svc := NewService()

	// start at 1001, but 1001 and 1005 exist
	result, err := svc.AllocateKeys(path, "TrL-1001", []string{"X", "Y", "Z"}, "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Allocations) != 3 {
		t.Fatalf("expected 3 allocations, got %d", len(result.Allocations))
	}
	// 1001 taken → use 1002
	if result.Allocations[0].Key != "TrL-1002" {
		t.Errorf("expected TrL-1002, got %s", result.Allocations[0].Key)
	}
	// 1003, 1004 free
	if result.Allocations[1].Key != "TrL-1003" {
		t.Errorf("expected TrL-1003, got %s", result.Allocations[1].Key)
	}
	// 1004 free → use 1004
	if result.Allocations[2].Key != "TrL-1004" {
		t.Errorf("expected TrL-1004, got %s", result.Allocations[2].Key)
	}
}

func TestAllocateKeys_EmptyValuesSkipped(t *testing.T) {
	path := writeSample(t, sampleWithPrefix)
	svc := NewService()

	result, err := svc.AllocateKeys(path, "TrL-1010", []string{"A", "", "C"}, "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Allocations) != 2 {
		t.Fatalf("expected 2 allocations, got %d", len(result.Allocations))
	}
}

func TestAllocateKeys_ReportsExistingMax(t *testing.T) {
	path := writeSample(t, sampleWithPrefix)
	svc := NewService()

	result, err := svc.AllocateKeys(path, "TrL-1010", []string{"A"}, "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if result.ExistingMaxNumericKey != 1005 {
		t.Errorf("expected 1005, got %d", result.ExistingMaxNumericKey)
	}
}

func TestUpsert_InsertNewEntry(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	entries := []models.ResxEntryInput{
		{Name: "NewKey", Value: "New Value"},
	}
	result, err := svc.UpsertEntriesPreserveFormat(path, entries, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed {
		t.Error("expected changed=true for new entry")
	}
	if len(result.InsertedKeys) != 1 || result.InsertedKeys[0] != "NewKey" {
		t.Errorf("expected InsertedKeys=[NewKey], got %v", result.InsertedKeys)
	}
}

func TestUpsert_UpdateExistingEntry(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	entries := []models.ResxEntryInput{
		{Name: "Hello", Value: "Updated Value"},
	}
	result, err := svc.UpsertEntriesPreserveFormat(path, entries, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed {
		t.Error("expected changed=true for update")
	}
	if len(result.UpdatedKeys) != 1 || result.UpdatedKeys[0] != "Hello" {
		t.Errorf("expected UpdatedKeys=[Hello], got %v", result.UpdatedKeys)
	}
}

func TestUpsert_UnchangedEntry(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	entries := []models.ResxEntryInput{
		{Name: "Hello", Value: "Xin chào"},
	}
	result, err := svc.UpsertEntriesPreserveFormat(path, entries, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed {
		t.Error("expected changed=false for unchanged entry")
	}
	if len(result.UnchangedKeys) != 1 || result.UnchangedKeys[0] != "Hello" {
		t.Errorf("expected UnchangedKeys=[Hello], got %v", result.UnchangedKeys)
	}
}

func TestUpsert_DryRunDoesNotWrite(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	originalData, _ := os.ReadFile(path)

	entries := []models.ResxEntryInput{
		{Name: "NewKey", Value: "New Value"},
	}
	_, err := svc.UpsertEntriesPreserveFormat(path, entries, true, false)
	if err != nil {
		t.Fatal(err)
	}

	// file should be unchanged
	currentData, _ := os.ReadFile(path)
	if string(currentData) != string(originalData) {
		t.Error("file was modified despite dryRun=true")
	}
}

func TestUpsert_CreateBackup(t *testing.T) {
	path := writeSample(t, sampleResx)
	svc := NewService()

	backupPath := path + ".bak"
	// remove any existing backup
	os.Remove(backupPath)

	entries := []models.ResxEntryInput{
		{Name: "NewKey", Value: "New Value"},
	}
	_, err := svc.UpsertEntriesPreserveFormat(path, entries, false, true)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Error("backup file was not created")
	}
	// cleanup
	os.Remove(backupPath)
}

func TestRegenerateDesigner_GenerateOnly(t *testing.T) {
	svc := NewService()
	dir := t.TempDir()

	resxPath := filepath.Join(dir, "Test.resx")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Greeting" xml:space="preserve">
    <value>Hello</value>
  </data>
  <data name="Farewell" xml:space="preserve">
    <value>Goodbye</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

	designerPath := filepath.Join(dir, "Test.designer.cs")
	result, err := svc.RegenerateDesigner(
		resxPath, designerPath, "", "MyApp.Resources", nil,
		"lf", "withoutbom", false, true, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.GeneratedClassName != "Test" {
		t.Errorf("expected class name 'Test', got '%s'", result.GeneratedClassName)
	}
	if result.Changed != true {
		t.Error("expected changed=true for new file")
	}
	if result.AppliedNewlineMode != "lf" {
		t.Errorf("expected lf newline, got '%s'", result.AppliedNewlineMode)
	}
	if result.WritesUtf8Bom {
		t.Error("expected no BOM")
	}
}

func TestRegenerateDesigner_WithExistingFile(t *testing.T) {
	svc := NewService()
	dir := t.TempDir()

	resxPath := filepath.Join(dir, "Strings.resx")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Key1" xml:space="preserve">
    <value>Value1</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

	designerPath := filepath.Join(dir, "Strings.designer.cs")
	designerContent := `//------------------------------------------------------------------------------
// <auto-generated>
//     This code was generated by a tool.
// </auto-generated>
//------------------------------------------------------------------------------

namespace MyApp.Resources {
    using System;
    
    [global::System.CodeDom.Compiler.GeneratedCodeAttribute("System.Resources.Tools.StronglyTypedResourceBuilder", "17.0.0.0")]
    [global::System.Diagnostics.DebuggerNonUserCodeAttribute()]
    [global::System.Runtime.CompilerServices.CompilerGeneratedAttribute()]
    internal class Strings {
        
        private static global::System.Resources.ResourceManager resourceMan;
        
        private static global::System.Globalization.CultureInfo resourceCulture;
        
        internal Strings() {
        }
        
        internal static global::System.Resources.ResourceManager ResourceManager {
            get {
                if (object.ReferenceEquals(resourceMan, null)) {
                    global::System.Resources.ResourceManager temp = new global::System.Resources.ResourceManager("MyApp.Resources.Strings", typeof(Strings).Assembly);
                    resourceMan = temp;
                }
                return resourceMan;
            }
        }
        
        internal static global::System.Globalization.CultureInfo Culture {
            get {
                return resourceCulture;
            }
            set {
                resourceCulture = value;
            }
        }
        
        /// <summary>
        ///   OldValue
        /// </summary>
        internal static string Key1 {
            get {
                return ResourceManager.GetString("Key1", resourceCulture);
            }
        }
    }
}
`
	if err := os.WriteFile(designerPath, []byte(designerContent), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := svc.RegenerateDesigner(
		resxPath, designerPath, "", "", nil,
		"preserve", "preserve", false, true, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed {
		t.Error("expected changed=true")
	}
}

func TestRegenerateDesigner_BadPaths(t *testing.T) {
	svc := NewService()
	_, err := svc.RegenerateDesigner("no.resx", "no.cs", "", "", nil, "", "", false, true, false)
	if err == nil {
		t.Error("expected error for non-existent .resx")
	}
}

func TestNormalizeWhitespace(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello   world  ", "hello world"},
		{"hello", "hello"},
		{"", ""},
		{"   ", ""},
		{"a   b   c", "a b c"},
	}
	for _, tt := range tests {
		result := NormalizeWhitespace(tt.input)
		if result != tt.expected {
			t.Errorf("NormalizeWhitespace(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
