package text

import "testing"

func TestDetect_CRLF(t *testing.T) {
	result := Detect("hello\r\nworld\r\n")
	if result != "\r\n" {
		t.Errorf("expected CRLF, got '%s'", Describe(result))
	}
}

func TestDetect_LF(t *testing.T) {
	result := Detect("hello\nworld\n")
	if result != "\n" {
		t.Errorf("expected LF, got '%s'", Describe(result))
	}
}

func TestDetect_Mixed(t *testing.T) {
	result := Detect("hello\r\nworld\n")
	if result != "\r\n" {
		t.Errorf("expected CRLF (first occurrence), got '%s'", Describe(result))
	}
}

func TestDetect_Empty(t *testing.T) {
	result := Detect("")
	if result != "\n" {
		t.Errorf("expected LF for empty, got '%s'", Describe(result))
	}
}

func TestNormalize_CRLFtoLF(t *testing.T) {
	result := Normalize("hello\r\nworld\r\n", "\n")
	expected := "hello\nworld\n"
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestNormalize_LFtoCRLF(t *testing.T) {
	result := Normalize("hello\nworld\n", "\r\n")
	expected := "hello\r\nworld\r\n"
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestNormalize_AlreadyNormalized(t *testing.T) {
	result := Normalize("hello\nworld\n", "\n")
	expected := "hello\nworld\n"
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestDescribe_CRLF(t *testing.T) {
	if Describe("\r\n") != "CRLF" {
		t.Errorf("expected CRLF, got %s", Describe("\r\n"))
	}
}

func TestDescribe_LF(t *testing.T) {
	if Describe("\n") != "LF" {
		t.Errorf("expected LF, got %s", Describe("\n"))
	}
}
