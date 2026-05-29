package utils

import "testing"

func TestGenerateToken(t *testing.T) {

	token, err := GenerateToken(1)

	if err != nil {
		t.Error("token should not error")
	}

	if token == "" {
		t.Error("token should not empty")
	}
}
