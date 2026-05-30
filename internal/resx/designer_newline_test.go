package resx

import (
	"testing"
)

func TestNormalizeMode_Explicit(t *testing.T) {
	mode := normalizeMode("crlf", "lf", "preserve")
	if mode != "crlf" {
		t.Errorf("expected 'crlf', got '%s'", mode)
	}
}

func TestNormalizeMode_EnvFallback(t *testing.T) {
	mode := normalizeMode("", "lf", "preserve")
	if mode != "lf" {
		t.Errorf("expected 'lf', got '%s'", mode)
	}
}

func TestNormalizeMode_Fallback(t *testing.T) {
	mode := normalizeMode("", "", "preserve")
	if mode != "preserve" {
		t.Errorf("expected 'preserve', got '%s'", mode)
	}
}

func TestNormalizeMode_TrimCase(t *testing.T) {
	mode := normalizeMode("  CRLF  ", "", "preserve")
	if mode != "crlf" {
		t.Errorf("expected 'crlf', got '%s'", mode)
	}
}

func TestResolveNewline_PreserveCRLF(t *testing.T) {
	r := ResolveNewline("preserve", "hello\r\nworld")
	if r.Value != "\r\n" {
		t.Errorf("expected CRLF, got '%s'", r.Value)
	}
}

func TestResolveNewline_PreserveLF(t *testing.T) {
	r := ResolveNewline("preserve", "hello\nworld")
	if r.Value != "\n" {
		t.Errorf("expected LF, got '%s'", r.Value)
	}
}

func TestResolveNewline_PreserveEmpty(t *testing.T) {
	r := ResolveNewline("preserve", "")
	if r.Value != "\r\n" {
		t.Errorf("expected CRLF fallback, got '%s'", r.Value)
	}
}

func TestResolveNewline_CRLF(t *testing.T) {
	r := ResolveNewline("crlf", "")
	if r.Value != "\r\n" {
		t.Errorf("expected CRLF, got '%s'", r.Value)
	}
}

func TestResolveNewline_LF(t *testing.T) {
	r := ResolveNewline("lf", "")
	if r.Value != "\n" {
		t.Errorf("expected LF, got '%s'", r.Value)
	}
}

func TestResolveNewline_Environment(t *testing.T) {
	r := ResolveNewline("environment", "")
	if r.Value != "\r\n" {
		t.Errorf("expected CRLF on windows, got '%s'", r.Value)
	}
}

func TestResolveBOM_PreserveWithBOM(t *testing.T) {
	data := []byte{0xEF, 0xBB, 0xBF, 'h', 'e', 'l', 'l', 'o'}
	r := ResolveBOM("preserve", data)
	if !r.WithBOM {
		t.Error("expected WithBOM=true")
	}
}

func TestResolveBOM_PreserveWithoutBOM(t *testing.T) {
	data := []byte{'h', 'e', 'l', 'l', 'o'}
	r := ResolveBOM("preserve", data)
	if r.WithBOM {
		t.Error("expected WithBOM=false")
	}
}

func TestResolveBOM_PreserveNil(t *testing.T) {
	r := ResolveBOM("preserve", nil)
	if r.WithBOM {
		t.Error("expected WithBOM=false for nil")
	}
}

func TestResolveBOM_WithBOM(t *testing.T) {
	r := ResolveBOM("withbom", nil)
	if !r.WithBOM {
		t.Error("expected WithBOM=true")
	}
}

func TestResolveBOM_WithoutBOM(t *testing.T) {
	r := ResolveBOM("withoutbom", []byte{0xEF, 0xBB, 0xBF, 'a'})
	if r.WithBOM {
		t.Error("expected WithBOM=false")
	}
}
