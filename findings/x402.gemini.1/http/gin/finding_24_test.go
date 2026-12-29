package gin_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
	ginmw "github.com/x402-foundation/x402/go/v2/http/gin"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding24Facilitator struct {
	settleCalled bool
}

func (f *finding24Facilitator) Verify(context.Context, []byte, []byte) (*x402.VerifyResponse, error) {
	return &x402.VerifyResponse{IsValid: true, Payer: "0x1111111111111111111111111111111111111111"}, nil
}
func (f *finding24Facilitator) Settle(context.Context, []byte, []byte) (*x402.SettleResponse, error) {
	f.settleCalled = true
	return &x402.SettleResponse{Success: true, Transaction: "0xtx", Network: "eip155:1"}, nil
}
func (f *finding24Facilitator) GetSupported(context.Context) (x402.SupportedResponse, error) {
	return x402.SupportedResponse{
		Kinds: []x402.SupportedKind{{X402Version: 2, Scheme: "exact", Network: "eip155:1"}},
	}, nil
}

type finding24Scheme struct{}

func (s *finding24Scheme) Scheme() string { return "exact" }
func (s *finding24Scheme) DefaultAssetTransferMethod() string {
	return x402.SDKDefaultAssetTransferMethod
}
func (s *finding24Scheme) PaymentFlows() map[string]x402.PaymentFlowConfig {
	return map[string]x402.PaymentFlowConfig{
		x402.SDKDefaultAssetTransferMethod: {
			Supported: []x402.PaymentFlowName{x402.PaymentFlowAuthorization},
			Default:   x402.PaymentFlowAuthorization,
		},
	}
}
func (s *finding24Scheme) ParsePrice(x402.Price, x402.Network) (x402.AssetAmount, error) {
	return x402.AssetAmount{Asset: "USDC", Amount: "1000", Extra: map[string]interface{}{}}, nil
}
func (s *finding24Scheme) EnhancePaymentRequirements(_ context.Context, req types.PaymentRequirements, _ types.SupportedKind, _ []string) (types.PaymentRequirements, error) {
	return req, nil
}

func TestFinding24_GinMiddlewareFlushesAbortedHandlerStatusAndBody(t *testing.T) {
	gin.SetMode(gin.TestMode)

	facilitator := &finding24Facilitator{}
	routes := x402http.RoutesConfig{
		"GET /protected": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{{
				Scheme:  "exact",
				PayTo:   "0x2222222222222222222222222222222222222222",
				Price:   "$0.01",
				Network: "eip155:1",
			}},
		},
	}

	router := gin.New()
	router.Use(ginmw.PaymentMiddlewareFromConfig(
		routes,
		ginmw.WithFacilitatorClient(facilitator),
		ginmw.WithScheme("eip155:1", &finding24Scheme{}),
		ginmw.WithSyncFacilitatorOnStart(true),
		ginmw.WithTimeout(5*time.Second),
	))
	router.GET("/protected", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
	})

	// First request without payment gets the exact PaymentRequirements from the 402 header.
	req402 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w402 := httptest.NewRecorder()
	router.ServeHTTP(w402, req402)
	if w402.Code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 probe, got %d", w402.Code)
	}
	prBytes, err := base64.StdEncoding.DecodeString(w402.Header().Get("PAYMENT-REQUIRED"))
	if err != nil {
		t.Fatalf("decode PAYMENT-REQUIRED: %v", err)
	}
	var pr types.PaymentRequired
	if err := json.Unmarshal(prBytes, &pr); err != nil {
		t.Fatalf("unmarshal PAYMENT-REQUIRED: %v", err)
	}

	// Second request includes a valid payment payload; downstream handler calls AbortWithStatusJSON(403, ...).
	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted:    pr.Accepts[0],
		Payload:     map[string]interface{}{"sig": "0xabc"},
	}
	payloadBytes, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("PAYMENT-SIGNATURE", base64.StdEncoding.EncodeToString(payloadBytes))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if facilitator.settleCalled {
		t.Fatal("expected payment not to settle when downstream handler aborted")
	}
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected aborted handler status 403, got %d (body=%q)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "access denied") {
		t.Fatalf("expected aborted handler body to contain %q, got %q", "access denied", w.Body.String())
	}
}
