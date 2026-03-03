package signedquery

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/go-viper/mapstructure/v2"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

type SignedQuery struct {
	Key []byte
}

var _ interface {
	graphql.OperationParameterMutator
	graphql.HandlerExtension
} = new(SignedQuery)

func (q *SignedQuery) ExtensionName() string {
	return "SignedQuery"
}

func (q *SignedQuery) Validate(schema graphql.ExecutableSchema) error {
	if len(q.Key) == 0 {
		return errors.New("Key must be specified")
	}
	return nil
}

type signedQueryExtension struct {
	Signature []byte `mapstructure:"signature"`
}

func calculateSignature(key []byte, input []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(input))
	return mac.Sum(nil)
}

func (q *SignedQuery) MutateOperationParameters(ctx context.Context, rawParams *graphql.RawParams) *gqlerror.Error {
	ext := new(signedQueryExtension)
	if err := mapstructure.Decode(rawParams.Extensions["signedQuery"], &ext); err != nil {
		return gqlerror.Errorf("Failed to decode extension; %v", err)
	}
	inputSig := ext.Signature

	calculatedSig := calculateSignature(q.Key, []byte(rawParams.Query))
	if !hmac.Equal(inputSig, calculatedSig) {
		return gqlerror.Errorf("Signature mismatch")
	}

	return nil
}
