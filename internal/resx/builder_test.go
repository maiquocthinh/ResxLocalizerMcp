package resx

import (
	"strings"
	"testing"

	"resxlocalizer/internal/models"
)

func TestParseBlocks_Count(t *testing.T) {
	blocks := ParseBlocks(sampleResx)
	if len(blocks) != 4 {
		t.Fatalf("expected 4 blocks, got %d", len(blocks))
	}
}

func TestParseBlocks_FirstBlock(t *testing.T) {
	blocks := ParseBlocks(sampleResx)
	b := blocks[0]
	if b.Name != "Hello" {
		t.Errorf("expected 'Hello', got '%s'", b.Name)
	}
	if b.Indent != "  " {
		t.Errorf("expected '  ', got '%s'", b.Indent)
	}
	if b.Start < 0 {
		t.Errorf("expected positive start, got %d", b.Start)
	}
	if b.Length <= 0 {
		t.Errorf("expected positive length, got %d", b.Length)
	}
}

func TestParseBlocks_Empty(t *testing.T) {
	blocks := ParseBlocks("")
	if len(blocks) != 0 {
		t.Errorf("expected 0 blocks, got %d", len(blocks))
	}
}

func TestParseBlocks_NoData(t *testing.T) {
	blocks := ParseBlocks("<root></root>")
	if len(blocks) != 0 {
		t.Errorf("expected 0 blocks, got %d", len(blocks))
	}
}

func TestRenderDataBlock_WithComment(t *testing.T) {
	comment := "Test comment"
	entry := models.ResxEntryInput{
		Name:    "TestKey",
		Value:   "Test value",
		Comment: &comment,
	}
	result := RenderDataBlock(entry, "  ", "\r\n")

	expected := "  <data name=\"TestKey\" xml:space=\"preserve\">\r\n" +
		"    <value>Test value</value>\r\n" +
		"    <comment>Test comment</comment>\r\n" +
		"  </data>\r\n"

	if result != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, result)
	}
}

func TestRenderDataBlock_WithoutComment(t *testing.T) {
	entry := models.ResxEntryInput{
		Name:  "SimpleKey",
		Value: "Simple value",
	}
	result := RenderDataBlock(entry, "\t", "\n")

	expected := "\t<data name=\"SimpleKey\" xml:space=\"preserve\">\n" +
		"\t  <value>Simple value</value>\n" +
		"\t</data>\n"

	if result != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, result)
	}
}

func TestRenderDataBlock_EscapesXML(t *testing.T) {
	entry := models.ResxEntryInput{
		Name:  `A&B<C>D"E`,
		Value: "a < b & c > d",
	}
	result := RenderDataBlock(entry, "  ", "\n")

	if !strings.Contains(result, "&amp;") {
		t.Error("expected &amp;")
	}
	if !strings.Contains(result, "&lt;") {
		t.Error("expected &lt;")
	}
	if strings.Contains(result, "&gt;") {
		t.Error("> should not be escaped")
	}
}

func TestApplyReplacements_Single(t *testing.T) {
	result := ApplyReplacements("hello world", []Replacement{{Start: 6, Length: 5, Content: "there"}})
	if result != "hello there" {
		t.Errorf("expected 'hello there', got '%s'", result)
	}
}

func TestApplyReplacements_Multiple(t *testing.T) {
	result := ApplyReplacements("aa bb cc", []Replacement{
		{Start: 0, Length: 2, Content: "xx"},
		{Start: 6, Length: 2, Content: "yy"},
	})
	if result != "xx bb yy" {
		t.Errorf("expected 'xx bb yy', got '%s'", result)
	}
}

func TestApplyReplacements_ReverseOrder(t *testing.T) {
	// Should handle overlapping ranges by reverse sorting
	result := ApplyReplacements("abcdef", []Replacement{
		{Start: 0, Length: 6, Content: "xyz"},
	})
	if result != "xyz" {
		t.Errorf("expected 'xyz', got '%s'", result)
	}
}

func TestApplyReplacements_Empty(t *testing.T) {
	result := ApplyReplacements("hello", nil)
	if result != "hello" {
		t.Errorf("expected 'hello', got '%s'", result)
	}
}

func TestBuildPreview_NewBlocksOnly(t *testing.T) {
	preview := BuildPreview([]string{"<data ..."}, nil, "\n")
	expected := "Inserted blocks:\n<data ..."
	if preview != expected {
		t.Errorf("expected '%s', got '%s'", expected, preview)
	}
}

func TestBuildPreview_UpdatedKeysOnly(t *testing.T) {
	preview := BuildPreview(nil, []string{"Key1", "Key2"}, "\n")
	expected := "Updated keys: Key1, Key2"
	if preview != expected {
		t.Errorf("expected '%s', got '%s'", expected, preview)
	}
}

func TestBuildPreview_Both(t *testing.T) {
	preview := BuildPreview([]string{"<data1>\n"}, []string{"Key1"}, "\n")
	if !strings.Contains(preview, "Inserted blocks:") {
		t.Error("expected 'Inserted blocks:'")
	}
	if !strings.Contains(preview, "Updated keys: Key1") {
		t.Error("expected 'Updated keys: Key1'")
	}
}

func TestBuildPreview_Empty(t *testing.T) {
	preview := BuildPreview(nil, nil, "\n")
	if preview != "" {
		t.Errorf("expected empty, got '%s'", preview)
	}
}

func TestNormalizeOptionalText_Nil(t *testing.T) {
	result := NormalizeOptionalText(nil)
	if result != nil {
		t.Error("expected nil")
	}
}

func TestNormalizeOptionalText_Empty(t *testing.T) {
	empty := ""
	result := NormalizeOptionalText(&empty)
	if result != nil {
		t.Error("expected nil for empty string")
	}
}

func TestNormalizeOptionalText_Whitespace(t *testing.T) {
	ws := "  "
	result := NormalizeOptionalText(&ws)
	if result != nil {
		t.Error("expected nil for whitespace")
	}
}

func TestNormalizeOptionalText_Valid(t *testing.T) {
	val := "  hello  "
	result := NormalizeOptionalText(&val)
	if result == nil {
		t.Fatal("expected non-nil")
	}
	if *result != "hello" {
		t.Errorf("expected 'hello', got '%s'", *result)
	}
}


