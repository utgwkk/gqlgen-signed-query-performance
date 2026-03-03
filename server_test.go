package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// Same as signedquery.calculateSignature
func calculateSignature(key []byte, input []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(input))
	return mac.Sum(nil)
}

func generateHugeQuery(n int) string {
	var sb strings.Builder
	sb.WriteString("{\n")
	for i := range n {
		fmt.Fprintf(&sb, "  hello%d: hello\n", i)
	}
	sb.WriteString("}\n")
	return sb.String()
}

func BenchmarkServeMux(b *testing.B) {
	type requestBody struct {
		Query      string         `json:"query"`
		Extensions map[string]any `json:"extensions,omitzero"`
	}
	for _, n := range []int{1, 10, 100, 1000} {
		query := generateHugeQuery(n)
		b.Run("N="+strconv.Itoa(n), func(b *testing.B) {
			b.Run("RawQuery", func(b *testing.B) {
				mux := NewServeMux(false)
				srv := httptest.NewServer(mux)
				b.Cleanup(srv.Close)
				client := srv.Client()
				reqBody, err := json.Marshal(&requestBody{Query: query})
				if err != nil {
					b.Fatal(err)
				}

				b.ResetTimer()
				for b.Loop() {
					resp, err := client.Post(srv.URL+"/query", "application/json", bytes.NewReader(reqBody))
					if err != nil {
						b.Fatal(err)
					}
					if _, err := io.Copy(io.Discard, resp.Body); err != nil {
						b.Fatal(err)
					}
					resp.Body.Close()
				}
			})

			b.Run("SignedQuery", func(b *testing.B) {
				mux := NewServeMux(true)
				srv := httptest.NewServer(mux)
				b.Cleanup(srv.Close)
				client := srv.Client()
				reqBody, err := json.Marshal(&requestBody{Query: query, Extensions: map[string]any{
					"signedQuery": map[string]any{
						"signature": calculateSignature([]byte("Kei"), []byte(query)),
					},
				}})
				if err != nil {
					b.Fatal(err)
				}

				b.ResetTimer()
				for b.Loop() {
					resp, err := client.Post(srv.URL+"/query", "application/json", bytes.NewReader(reqBody))
					if err != nil {
						b.Fatal(err)
					}

					if _, err := io.Copy(io.Discard, resp.Body); err != nil {
						b.Fatal(err)
					}
					resp.Body.Close()
				}
			})
		})
	}
}
