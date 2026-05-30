package text

import "testing"

func TestEscapeAttr_Ampersand(t *testing.T) {
	result := EscapeAttr("a&b")
	if result != "a&amp;b" {
		t.Errorf("expected 'a&amp;b', got '%s'", result)
	}
}

func TestEscapeAttr_LessThan(t *testing.T) {
	result := EscapeAttr("a<b")
	if result != "a&lt;b" {
		t.Errorf("expected 'a&lt;b', got '%s'", result)
	}
}

func TestEscapeAttr_Quote(t *testing.T) {
	result := EscapeAttr(`a"b`)
	if result != "a&quot;b" {
		t.Errorf("expected 'a&quot;b', got '%s'", result)
	}
}

func TestEscapeAttr_GreaterThan(t *testing.T) {
	result := EscapeAttr("a>b")
	if result != "a>b" {
		t.Errorf("expected 'a>b' (not escaped), got '%s'", result)
	}
}

func TestEscapeAttr_All(t *testing.T) {
	result := EscapeAttr(`<hello & "world">`)
	expected := `&lt;hello &amp; &quot;world&quot;>`
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestEscapeAttr_Unicode(t *testing.T) {
	result := EscapeAttr("aộb")
	if result != "aộb" {
		t.Errorf("expected 'aộb', got '%s'", result)
	}
}

func TestEscapeElem_Ampersand(t *testing.T) {
	result := EscapeElem("a&b")
	if result != "a&amp;b" {
		t.Errorf("expected 'a&amp;b', got '%s'", result)
	}
}

func TestEscapeElem_LessThan(t *testing.T) {
	result := EscapeElem("a<b")
	if result != "a&lt;b" {
		t.Errorf("expected 'a&lt;b', got '%s'", result)
	}
}

func TestEscapeElem_GreaterThan(t *testing.T) {
	result := EscapeElem("a>b")
	if result != "a>b" {
		t.Errorf("expected 'a>b' (not escaped), got '%s'", result)
	}
}

func TestEscapeElem_Unicode(t *testing.T) {
	result := EscapeElem("aộb")
	if result != "aộb" {
		t.Errorf("expected 'aộb', got '%s'", result)
	}
}

func TestEscapeElem_Empty(t *testing.T) {
	result := EscapeElem("")
	if result != "" {
		t.Errorf("expected '', got '%s'", result)
	}
}
