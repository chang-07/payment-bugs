package mcp

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding03Caller struct {
	calls     int
	remaining []time.Duration
	required  map[string]any
}

func (c *finding03Caller) CallTool(ctx context.Context, _ *mcp.CallToolParams) (*mcp.CallToolResult, error) {
	c.calls++
	if d, ok := ctx.Deadline(); ok {
		c.remaining = append(c.remaining, time.Until(d))
	} else {
		c.remaining = append(c.remaining, -1)
	}
	if c.calls == 1 {
		raw, _ := json.Marshal(c.required)
		return &mcp.CallToolResult{
			IsError:           true,
			StructuredContent: c.required,
			Content:           []mcp.Content{&mcp.TextContent{Text: string(raw)}},
		}, nil
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil
}

type finding03Scheme struct{}

func (finding03Scheme) Scheme() string { return "exact" }

func (finding03Scheme) CreatePaymentPayload(_ context.Context, _ types.PaymentRequirements, _ x402.PaymentPayloadContext) (types.PaymentPayload, error) {
	return types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{"sig": "0x01"}}, nil
}

// The recovery retry of a paid tool call must honor Options.MaxRequestTimeout
// exactly like the first paid call does.
func TestFinding03_RecoveryRetryHonorsMaxRequestTimeout(t *testing.T) {
	accepted := types.PaymentRequirements{
		Scheme:            "exact",
		Network:           "eip155:84532",
		Asset:             "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Amount:            "1000",
		PayTo:             "0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
		MaxTimeoutSeconds: 300,
	}
	acceptedJSON, _ := json.Marshal(accepted)
	var acceptedMap map[string]any
	_ = json.Unmarshal(acceptedJSON, &acceptedMap)

	caller := &finding03Caller{required: map[string]any{
		"x402Version": float64(2),
		"error":       "payment_required",
		"resource":    map[string]any{"url": "mcp://tool/weather"},
		"accepts":     []any{acceptedMap},
	}}

	paymentClient := x402.Newx402Client()
	paymentClient.DisableSpendControls()
	paymentClient.Register("eip155:84532", finding03Scheme{})
	paymentClient.OnPaymentResponse(func(_ context.Context, _ x402.PaymentResponseContext) (x402.PaymentResponseResult, error) {
		return x402.PaymentResponseResult{Recovered: true}, nil
	})

	client := NewX402MCPClient(caller, paymentClient, Options{MaxRequestTimeout: 2 * time.Second})

	payload := types.PaymentPayload{X402Version: 2, Accepted: accepted, Payload: map[string]interface{}{"sig": "0x00"}}
	if _, err := client.CallToolWithPayment(context.Background(), "weather", map[string]interface{}{}, payload); err != nil {
		t.Fatalf("CallToolWithPayment: %v", err)
	}
	if caller.calls != 2 {
		t.Fatalf("expected a recovery retry (2 calls), got %d", caller.calls)
	}
	for i, rem := range caller.remaining {
		if rem < 0 {
			t.Fatalf("call %d had no deadline", i+1)
		}
		if rem > 2*time.Second+500*time.Millisecond {
			t.Errorf("call %d deadline %v exceeds MaxRequestTimeout of 2s", i+1, rem)
		}
	}
}
