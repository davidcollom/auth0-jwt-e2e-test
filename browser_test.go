package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/require"
)

const BaseURL = "https://httpbin.org"

func TestHomepage(t *testing.T) {
	// Skip if Auth0 tests are disabled or JWT token is not available
	if os.Getenv("SKIP_AUTH0_TESTS") == "true" || JWTToken == "" {
		t.Skip("Skipping browser test - Auth0 integration not available")
	}

	t.Logf("Starting homepage test...")
	done := make(chan bool)
	var requestID network.RequestID

	ctx, cancel := chromedp.NewContext(t.Context(), chromedp.WithListener(func(v any) {
		switch ev := v.(type) {
		case *network.EventRequestWillBeSent:
			log.Printf("EventRequestWillBeSent: %v: %v", ev.RequestID, ev.Request.URL)
			requestID = ev.RequestID
		case *network.EventLoadingFinished:
			log.Printf("EventLoadingFinished: %v", ev.RequestID)
			if ev.RequestID == requestID {
				close(done)
			}
		}
	}))
	defer cancel()

	t.Logf("Beginning capture setup")

	err := chromedp.Do(ctx,
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := cdp.Call(ctx, target, network.Enable, network.EnableParams{})
			return err
		}),
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := cdp.Call(ctx, target, network.SetExtraHTTPHeaders, network.SetExtraHTTPHeadersParams{
				Headers: network.Headers{"Authorization": "Bearer " + JWTToken},
			})
			return err
		}),
		chromedp.Navigate(BaseURL+"/bearer"),
	)
	require.NoError(t, err, "failed to navigate to /bearer")

	<-done // wait for the response body to be retrieved

	response, err := chromedp.Call(ctx, network.GetResponseBody, network.GetResponseBodyParams{RequestID: requestID})
	require.NoError(t, err, "failed to retrieve response body")
	buf := response.Body
	require.NotEmpty(t, buf, "response body should not be empty")

	t.Logf("✅ JSON body from /bearer")
	var jsonBody JsonResponse
	require.NoError(t, json.Unmarshal(buf, &jsonBody))

	require.True(t, jsonBody.Authenticated, "authenticated key missing or wrong type")
	require.NotEmpty(t, jsonBody.Token, "token key missing or wrong type")
	// Skipping JWT token validation as requested
	token, _, err := new(jwt.Parser).ParseUnverified(jsonBody.Token, jwt.MapClaims{})
	require.NoError(t, err, "failed to parse JWT token (unverified)")
	// Validate the alg is what you expect:
	require.IsType(t, &jwt.SigningMethodRSA{}, token.Method, "unexpected signing method")
	require.Equal(t, "JWT", token.Header["typ"], "unexpected signing algorithm")

	// Set the issuer to match the expected value
	require.Contains(t, token.Claims.(jwt.MapClaims)["iss"], "auth0.com", "unexpected issuer")
	require.Contains(t, token.Claims.(jwt.MapClaims)["aud"], BaseURL, "unexpected audience")

	require.NoError(t, err, "failed to parse/verify JWT token")
}

type JsonResponse struct {
	Authenticated bool   `json:"authenticated,omitempty"`
	Token         string `json:"token,omitempty"`
}
