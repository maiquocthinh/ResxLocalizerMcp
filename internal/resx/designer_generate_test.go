package resx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizePropertyName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"SimpleKey", "SimpleKey"},
		{"dot.separated.key", "dot_separated_key"},
		{"key with spaces", "key_with_spaces"},
		{"special!chars", "special_chars"},
		{"", ""},
	}
	for _, tt := range tests {
		got := sanitizePropertyName(tt.input)
		if got != tt.expected {
			t.Errorf("sanitizePropertyName(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestGenerateHeader(t *testing.T) {
	result := generateHeader("MyApp.Resources", "Strings", false)
	if !strings.Contains(result, "namespace MyApp.Resources") {
		t.Error("missing namespace")
	}
	if !strings.Contains(result, "internal class Strings") {
		t.Error("expected internal class")
	}
	if strings.Contains(result, "public class") {
		t.Error("unexpected public class")
	}
	if !strings.Contains(result, "auto-generated") {
		t.Error("missing auto-generated header")
	}
}

func TestGenerateHeader_Public(t *testing.T) {
	result := generateHeader("App", "Res", true)
	if !strings.Contains(result, "public class Res") {
		t.Error("expected public class")
	}
}

func TestGenerateFields(t *testing.T) {
	result := generateFields()
	if !strings.Contains(result, "resourceMan") {
		t.Error("missing resourceMan")
	}
	if !strings.Contains(result, "resourceCulture") {
		t.Error("missing resourceCulture")
	}
}

func TestGenerateConstructor(t *testing.T) {
	result := generateConstructor("Strings", false)
	if !strings.Contains(result, "internal Strings()") {
		t.Error("missing constructor")
	}
}

func TestGenerateResourceManagerProperty(t *testing.T) {
	result := generateResourceManagerProperty("MyApp.Resources.Strings", "Strings")
	if !strings.Contains(result, `"MyApp.Resources.Strings"`) {
		t.Error("missing base name in resource manager")
	}
	if !strings.Contains(result, "typeof(Strings)") {
		t.Error("missing typeof")
	}
}

func TestGenerateCultureProperty(t *testing.T) {
	result := generateCultureProperty()
	if !strings.Contains(result, "CultureInfo Culture") {
		t.Error("missing Culture property")
	}
	if !strings.Contains(result, "resourceCulture = value") {
		t.Error("missing setter")
	}
}

func TestGeneratePropertyBlock(t *testing.T) {
	result := generatePropertyBlock("TestKey", "Hello World", false)
	if !strings.Contains(result, "internal static string TestKey") {
		t.Error("expected internal static string TestKey")
	}
	if !strings.Contains(result, `"TestKey"`) {
		t.Error("missing key in GetString")
	}
	if !strings.Contains(result, "Hello World") {
		t.Error("missing summary value")
	}
}

func TestGeneratePropertyBlock_Public(t *testing.T) {
	result := generatePropertyBlock("PubKey", "Public Value", true)
	if !strings.Contains(result, "public static string PubKey") {
		t.Error("expected public static string")
	}
}

func TestGeneratePropertyBlock_SanitizesName(t *testing.T) {
	result := generatePropertyBlock("my.key", "val", false)
	if !strings.Contains(result, "static string my_key") {
		t.Error("expected sanitized name my_key")
	}
}

func TestGenerateFooter(t *testing.T) {
	result := generateFooter()
	if !strings.Contains(result, "}") {
		t.Error("missing closing braces")
	}
}

func TestGenerateDesigner(t *testing.T) {
	dir := t.TempDir()
	resxPath := filepath.Join(dir, "Test.resx")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Greeting" xml:space="preserve">
    <value>Hello World</value>
  </data>
  <data name="Farewell" xml:space="preserve">
    <value>Goodbye</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

		result, unmatchable, err := GenerateDesigner(resxPath, "", "MyApp.Resources", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(unmatchable) != 0 {
		t.Fatalf("expected no unmatchable, got %v", unmatchable)
	}

	checks := []string{
		"namespace MyApp.Resources",
		"internal class Test",
		"internal static string Greeting",
		`"Greeting"`,
		"Hello World",
		"internal static string Farewell",
		`"Farewell"`,
		"Goodbye",
		"resourceMan",
		"resourceCulture",
		"internal Test()",
		"ResourceManager",
		"Culture",
	}
	for _, c := range checks {
		if !strings.Contains(result, c) {
			t.Errorf("missing expected content: %s", c)
		}
	}
}

func TestGenerateDesigner_WithBaseName(t *testing.T) {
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

	result, _, err := GenerateDesigner(resxPath, "CustomBase", "Ns", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, `"CustomBase"`) {
		t.Error("expected custom base name in ResourceManager")
	}
	if !strings.Contains(result, "public class CustomBase") {
		t.Error("expected public class CustomBase")
	}
}

func TestGenerateDesigner_ExplicitNamespace(t *testing.T) {
	dir := t.TempDir()
	resxPath := filepath.Join(dir, "Test.resx")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="A" xml:space="preserve">
    <value>1</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

	result, _, err := GenerateDesigner(resxPath, "", "Custom.Namespace", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "namespace Custom.Namespace") {
		t.Error("expected custom namespace")
	}
}

func TestGenerateDesigner_FileNotFound(t *testing.T) {
	_, _, err := GenerateDesigner("nonexistent.resx", "", "Ns", "", false)
	if err == nil {
		t.Fatal("expected error")
	}
}
