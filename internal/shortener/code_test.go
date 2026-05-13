package shortener

import (
	"errors"
	"testing"
)

func TestGenerateCode_LengthRespected(t *testing.T) {
	for _, n := range []int{4, 7, 12, 22} {
		code, err := GenerateCode(n)
		if err != nil {
			t.Fatalf("GenerateCode(%d): %v", n, err)
		}
		if len(code) != n {
			t.Errorf("GenerateCode(%d) returned %q (len=%d)", n, code, len(code))
		}
	}
}

func TestGenerateCode_RejectsInvalidLength(t *testing.T) {
	_, err := GenerateCode(0)
	if !errors.Is(err, ErrInvalidLength) {
		t.Errorf("expected ErrInvalidLength, got %v", err)
	}
}
