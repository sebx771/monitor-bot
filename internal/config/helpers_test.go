package config

import (
	"testing"
)

func TestLoadIndexedTokens(t *testing.T) {
	t.Run("indexed tokens", func(t *testing.T) {
		unsetEnv(t, "TEST_TOKEN")
		t.Setenv("TEST_TOKEN_1", "tok-1")
		t.Setenv("TEST_TOKEN_2", "  tok-2  ")
		unsetEnv(t, "TEST_TOKEN_3")

		tokens, err := LoadIndexedTokens("TEST_TOKEN")
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if len(tokens) != 2 || tokens[0] != "tok-1" || tokens[1] != "tok-2" {
			t.Fatalf("unexpected tokens: %v", tokens)
		}
	})

	t.Run("single fallback token", func(t *testing.T) {
		unsetEnv(t, "TEST_TOKEN_1")
		t.Setenv("TEST_TOKEN", "single-tok")

		tokens, err := LoadIndexedTokens("TEST_TOKEN")
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if len(tokens) != 1 || tokens[0] != "single-tok" {
			t.Fatalf("unexpected tokens: %v", tokens)
		}
	})

	t.Run("missing all tokens", func(t *testing.T) {
		unsetEnv(t, "TEST_TOKEN_1")
		unsetEnv(t, "TEST_TOKEN")

		if _, err := LoadIndexedTokens("TEST_TOKEN"); err == nil {
			t.Fatal("expected error when no tokens are set")
		}
	})
}
