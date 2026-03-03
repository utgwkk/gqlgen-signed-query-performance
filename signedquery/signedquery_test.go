package signedquery

import (
	"testing"

	"github.com/99designs/gqlgen/graphql"
)

func TestMutateOperationParameters(t *testing.T) {
	key := []byte("abcdefg")
	ext := &SignedQuery{Key: key}
	const query = "{ hello }"

	t.Run("OK", func(t *testing.T) {
		t.Parallel()

		calculatedSig := calculateSignature(key, []byte(query))

		rawParams := &graphql.RawParams{
			Query: query,
			Extensions: map[string]any{
				"signedQuery": map[string][]byte{
					"signature": calculatedSig,
				},
			},
		}

		gqlErr := ext.MutateOperationParameters(t.Context(), rawParams)
		if gqlErr != nil {
			t.Errorf("Expected nil, but got: %v", gqlErr)
		}
	})

	t.Run("invalid sigunature", func(t *testing.T) {
		t.Parallel()

		rawParams := &graphql.RawParams{
			Query: query,
			Extensions: map[string]any{
				"signedQuery": map[string][]byte{
					"signature": []byte("invalid"),
				},
			},
		}

		gqlErr := ext.MutateOperationParameters(t.Context(), rawParams)
		if gqlErr == nil {
			t.Error("Expected error, but got nil")
		}
	})

	t.Run("signedQuery.signature field not set", func(t *testing.T) {
		t.Parallel()

		rawParams := &graphql.RawParams{
			Query: query,
			Extensions: map[string]any{
				"signedQuery": map[string][]byte{},
			},
		}

		gqlErr := ext.MutateOperationParameters(t.Context(), rawParams)
		if gqlErr == nil {
			t.Error("Expected error, but got nil")
		}
	})

	t.Run("signedQuery field not set", func(t *testing.T) {
		t.Parallel()

		rawParams := &graphql.RawParams{
			Query:      query,
			Extensions: map[string]any{},
		}

		gqlErr := ext.MutateOperationParameters(t.Context(), rawParams)
		if gqlErr == nil {
			t.Error("Expected error, but got nil")
		}
	})
}
