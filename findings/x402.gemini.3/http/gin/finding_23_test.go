package gin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	x402 "github.com/x402-foundation/x402/go/v2"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

func TestFinding23_GinMiddlewareFlushesAbortedHandlerResponse(t *testing.T) {
	router := createTestRouter()
	routes := x402http.RoutesConfig{
		"GET /protected": {
			Accepts: x402http.PaymentOptions{
				{
					Scheme:  "exact",
					PayTo:   "0xtest",
					Price:   "$1.00",
					Network: "eip155:1",
				},
			},
		},
	}

	mockFacilitator := &mockFacilitatorClient{}
	mockScheme := &mockSchemeServer{scheme: "exact"}

	router.Use(PaymentMiddlewareFromConfig(
		routes,
		WithFacilitatorClient(mockFacilitator),
		WithScheme(x402.Network("eip155:1"), mockScheme),
		WithSyncFacilitatorOnStart(true),
	))

	router.GET("/protected", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("PAYMENT-SIGNATURE", createPaymentHeader("0xtest"))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("response status = %d, want %d (aborted handler response was buffered and dropped)", w.Code, http.StatusForbidden)
	}
	if !strings.Contains(w.Body.String(), "access denied") {
		t.Fatalf("response body = %q, want it to contain %q", w.Body.String(), "access denied")
	}
}
