package text

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasBOM_WithBOM(t *testing.T) {
	data := []byte{0xEF, 0xBB, 0xBF, 'a', 'b', 'c'}
	if !HasBOM(data) {
		t.Error("expected HasBOM to be true")
	}
}

func TestHasBOM_WithoutBOM(t *testing.T) {
	data := []byte{'a', 'b', 'c'}
	if HasBOM(data) {
		t.Error("expected HasBOM to be false")
	}
}

func TestHasBOM_Empty(t *testing.T) {
	if HasBOM(nil) {
		t.Error("expected HasBOM to be false for nil")
	}
	if HasBOM([]byte{}) {
		t.Error("expected HasBOM to be false for empty")
	}
}

func TestStripBOM_WithBOM(t *testing.T) {
	data := []byte{0xEF, 0xBB, 0xBF, 'a', 'b', 'c'}
	result := StripBOM(data)
	if string(result) != "abc" {
		t.Errorf("expected 'abc', got '%s'", string(result))
	}
}

func TestStripBOM_WithoutBOM(t *testing.T) {
	data := []byte{'a', 'b', 'c'}
	result := StripBOM(data)
	if string(result) != "abc" {
		t.Errorf("expected 'abc', got '%s'", string(result))
	}
}

func TestStripBOM_Nil(t *testing.T) {
	result := StripBOM(nil)
	if result != nil {
		t.Error("expected nil")
	}
}

func TestDecodeUTF8_WithBOM(t *testing.T) {
	data := []byte{0xEF, 0xBB, 0xBF, 'h', 'e', 'l', 'l', 'o'}
	result := DecodeUTF8(data)
	if result != "hello" {
		t.Errorf("expected 'hello', got '%s'", result)
	}
}

func TestDecodeUTF8_WithoutBOM(t *testing.T) {
	data := []byte{'h', 'e', 'l', 'l', 'o'}
	result := DecodeUTF8(data)
	if result != "hello" {
		t.Errorf("expected 'hello', got '%s'", result)
	}
}

func TestDecodeUTF8_Unicode(t *testing.T) {
	data := []byte{0xEF, 0xBB, 0xBF, 0xe1, 0xbb, 0x99}
	result := DecodeUTF8(data)
	expected := "ộ"
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestWriteUTF8_WithBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "withbom.txt")
	err := WriteUTF8(path, "hello", true)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !HasBOM(data) {
		t.Error("expected BOM")
	}
	if string(StripBOM(data)) != "hello" {
		t.Errorf("expected 'hello', got '%s'", string(StripBOM(data)))
	}
}

func TestWriteUTF8_WithoutBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nobom.txt")
	err := WriteUTF8(path, "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if HasBOM(data) {
		t.Error("expected no BOM")
	}
	if string(data) != "hello" {
		t.Errorf("expected 'hello', got '%s'", string(data))
	}
}
