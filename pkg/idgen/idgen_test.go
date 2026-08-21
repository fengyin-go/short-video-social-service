package idgen

import (
	"strings"
	"testing"
)

func TestHex(t *testing.T) {
	h := Hex()
	if len(h) != 16 {
		t.Fatalf("hex length want 16, got %d", len(h))
	}
	h2 := Hex()
	if h == h2 {
		t.Fatalf("hex should be random")
	}
}

func TestHexN(t *testing.T) {
	h := HexN(4)
	if len(h) != 8 {
		t.Fatalf("hexn(4) length want 8, got %d", len(h))
	}
	h2 := HexN(0)
	if len(h2) != 16 {
		t.Fatalf("hexn(0) default length want 16, got %d", len(h2))
	}
	h3 := HexN(-1)
	if len(h3) != 16 {
		t.Fatalf("hexn(-1) default length want 16, got %d", len(h3))
	}
}

func TestShort(t *testing.T) {
	s1 := Short()
	s2 := Short()
	if s1 == s2 {
		t.Fatalf("short should be unique")
	}
	if len(s1) == 0 {
		t.Fatalf("short not empty")
	}
	for _, c := range s1 {
		if !strings.Contains(base62Chars, string(c)) {
			t.Fatalf("short contains invalid char: %c", c)
		}
	}
}

func TestShortSequence(t *testing.T) {
	// Reset seq for test predictability not possible, but we can check ordering
	s1 := Short()
	s2 := Short()
	if s1 == s2 {
		t.Fatalf("sequence should advance")
	}
}
