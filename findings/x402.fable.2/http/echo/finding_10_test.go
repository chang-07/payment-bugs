package echo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	x402http "github.com/x402-foundation/x402/go/v2/http"
)

// Same contract as the net/http adapter: an unpaid API request gets a 402 with
// the PAYMENT-REQUIRED header and a JSON object body. The Echo adapter
// serialized a nil body and sent the JSON literal `null`, which breaks clients
// that read the 402 body as an object before paying.
func TestFinding10_EchoUnpaid402BodyIsJSONObject(t *testing.T) {
	routes := x402http.RoutesConfig{
		"GET /api": x402http.RouteConfig{
			Accepts: x402http.PaymentOptions{
				{Scheme: "exact", PayTo: "0xtest", Price: "$1.00", Network: "eip155:1"},
			},
		},
	}

	e := createTestEcho()
	e.Use(PaymentMiddlewareFromConfig(routes,
		WithFacilitatorClient(&mockFacilitatorClient{}),
		WithScheme("eip155:1", &mockSchemeServer{scheme: "exact"}),
		WithSyncFacilitatorOnStart(true),
		WithTimeout(5*time.Second),
	))
	e.GET("/api", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{"data": "protected"})
	})

	req := httptest.NewRequest("GET", "/api", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)

	if w.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d, want 402", w.Code)
	}
	if w.Header().Get("PAYMENT-REQUIRED") == "" {
		t.Fatal("expected PAYMENT-REQUIRED header")
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("402 body %q is not a JSON object: %v", w.Body.String(), err)
	}
	if body == nil || strings.TrimSpace(w.Body.String()) == "null" {
		t.Fatalf("402 body = %q, want a JSON object such as {}", w.Body.String())
	}
}
