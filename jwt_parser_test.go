package main

import (
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v4"
)

func TestJWTParserMalformedSegments(t *testing.T) {
	for _, input := range []string{strings.Repeat(".", 1<<20), "eyJhbGciOiJIUzI1NiJ9." + strings.Repeat(".", 1<<20), "no-segments"} {
		if _, _, err := new(jwt.Parser).ParseUnverified(input, jwt.MapClaims{}); err == nil {
			t.Fatal("accepted token with an invalid number of segments")
		}
	}
}

func TestJWTParserPreservesClaims(t *testing.T) {
	encoded, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"aud": "https://httpbin.org", "iss": "https://example.auth0.com"}).SignedString([]byte("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := new(jwt.Parser).ParseUnverified(encoded, jwt.MapClaims{})
	if err != nil {
		t.Fatal(err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["aud"] != "https://httpbin.org" || claims["iss"] != "https://example.auth0.com" {
		t.Fatalf("claims changed: %#v", token.Claims)
	}
}
