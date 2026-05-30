package resx

import (
	"os"
	"path/filepath"
	"testing"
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
  <data name="TrL-1001" xml:space="preserve">
    <value>Some value</value>
  </data>
  <data name="TrL-1005" xml:space="preserve">
    <value>Another value</value>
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

func TestGetDataElements_ReturnsAllEntries(t *testing.T) {
	path := writeSample(t, sampleResx)
	entries, err := GetDataElements(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(entries))
	}
}

func TestGetDataElements_HelloEntry(t *testing.T) {
	path := writeSample(t, sampleResx)
	entries, _ := GetDataElements(path)
	entry := entries[0]
	if entry.Name != "Hello" {
		t.Errorf("expected 'Hello', got '%s'", entry.Name)
	}
	if entry.Value != "Xin chào" {
		t.Errorf("expected 'Xin chào', got '%s'", entry.Value)
	}
	if entry.Comment != "" {
		t.Errorf("expected empty comment, got '%s'", entry.Comment)
	}
}

func TestGetDataElements_GoodbyeEntry(t *testing.T) {
	path := writeSample(t, sampleResx)
	entries, _ := GetDataElements(path)
	entry := entries[1]
	if entry.Name != "Goodbye" {
		t.Errorf("expected 'Goodbye', got '%s'", entry.Name)
	}
	if entry.Comment != "Farewell message" {
		t.Errorf("expected 'Farewell message', got '%s'", entry.Comment)
	}
}

func TestGetDataElements_FileNotFound(t *testing.T) {
	_, err := GetDataElements("nonexistent.resx")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestGetExistingKeys_ReturnsMatchingKeys(t *testing.T) {
	path := writeSample(t, sampleResx)
	keys, max, err := GetExistingKeys(path, "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
	if !keys[1001] {
		t.Error("expected key 1001")
	}
	if !keys[1005] {
		t.Error("expected key 1005")
	}
	if max != 1005 {
		t.Errorf("expected max 1005, got %d", max)
	}
}

func TestGetExistingKeys_NoMatch(t *testing.T) {
	path := writeSample(t, sampleResx)
	keys, max, err := GetExistingKeys(path, "XYZ-")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Errorf("expected 0 keys, got %d", len(keys))
	}
	if max != 0 {
		t.Errorf("expected max 0, got %d", max)
	}
}

func TestTryParseKey_Valid(t *testing.T) {
	num, ok := TryParseKey("TrL-7974", "TrL-")
	if !ok {
		t.Fatal("expected ok")
	}
	if num != 7974 {
		t.Errorf("expected 7974, got %d", num)
	}
}

func TestTryParseKey_WrongPrefix(t *testing.T) {
	_, ok := TryParseKey("ABC-123", "TrL-")
	if ok {
		t.Error("expected not ok")
	}
}

func TestTryParseKey_NonNumeric(t *testing.T) {
	_, ok := TryParseKey("TrL-abc", "TrL-")
	if ok {
		t.Error("expected not ok")
	}
}

func TestParseKey_Valid(t *testing.T) {
	num, err := ParseKey("TrL-42", "TrL-")
	if err != nil {
		t.Fatal(err)
	}
	if num != 42 {
		t.Errorf("expected 42, got %d", num)
	}
}

func TestParseKey_Invalid(t *testing.T) {
	_, err := ParseKey("ABC-123", "TrL-")
	if err == nil {
		t.Error("expected error")
	}
}
