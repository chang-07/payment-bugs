package mcp_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	x402 "github.com/x402-foundation/x402/go/v2"
	x402mcp "github.com/x402-foundation/x402/go/v2/mcp"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding03Caller struct {
	results  []*mcpsdk.CallToolResult
	callIdx  int
	timeouts []time.Duration
}

func (c *finding03Caller) CallTool(ctx context.Context, _ *mcpsdk.CallToolParams) (*mcpsdk.CallToolResult, error) {
	if d, ok := ctx.Deadline(); ok {
		c.timeouts = append(c.timeouts, time.Until(d))
	} else {
		c.timeouts = append(c.timeouts, 0)
	}
	res := c.results[c.callIdx]
	c.callIdx++
	return res, nil
}

type finding03SchemeClient struct{}

func (s *finding03SchemeClient) Scheme() string { return "exact" }
func (s *finding03SchemeClient) CreatePaymentPayload(
	_ context.Context,
	_ types.PaymentRequirements,
	_ x402.PaymentPayloadContext,
) (types.PaymentPayload, error) {
	return types.PaymentPayload{
		X402Version: 2,
		Payload:     map[string]interface{}{"sig": "0xabc"},
	}, nil
}

func (s *finding03SchemeClient) OnPaymentResponse(
	_ context.Context,
	prCtx x402.PaymentResponseContext,
) (x402.PaymentResponseResult, error) {
	if prCtx.PaymentRequired != nil {
		return x402.PaymentResponseResult{Recovered: true}, nil
	}
	return x402.PaymentResponseResult{}, nil
}

func finding03Make402Result(t *testing.T, pr types.PaymentRequired) *mcpsdk.CallToolResult {
	t.Helper()
	b, err := json.Marshal(pr)
	if err != nil {
		t.Fatalf("marshal payment required: %v", err)
	}
	var sc map[string]interface{}
	if err := json.Unmarshal(b, &sc); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
	return &mcpsdk.CallToolResult{
		IsError:           true,
		StructuredContent: sc,
		Content:           []mcpsdk.Content{&mcpsdk.TextContent{Text: string(b)}},
	}
}

func TestFinding03_CorrectiveRetryRespectsMaxRequestTimeout(t *testing.T) {
	pr := types.PaymentRequired{
		X402Version: 2,
		Accepts: []types.PaymentRequirements{{
			Scheme:            "exact",
			Network:           "eip155:84532",
			Amount:            "1000",
			Asset:             "USDC",
			PayTo:             "0xrecipient",
			MaxTimeoutSeconds: 3600, // 1 hour — exceeds MaxRequestTimeout
		}},
	}

	maxTimeout := 20 * time.Second
	caller := &finding03Caller{
		results: []*mcpsdk.CallToolResult{
			finding03Make402Result(t, pr), // initial unpaid call -> 402
			finding03Make402Result(t, pr), // first paid call -> corrective 402
			{
				IsError: false,
				Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: "ok"}},
				Meta: mcpsdk.Meta{
					x402mcp.MCP_PAYMENT_RESPONSE_META_KEY: map[string]interface{}{
						"success":     true,
						"transaction": "0xtx",
						"network":     "eip155:84532",
					},
				},
			},
		},
	}

	paymentClient := x402.Newx402Client(x402.WithSpendControlsDisabled())
	paymentClient.Register("eip155:84532", &finding03SchemeClient{})

	client := x402mcp.NewX402MCPClient(caller, paymentClient, x402mcp.Options{
		AutoPayment:       x402mcp.BoolPtr(true),
		MaxRequestTimeout: maxTimeout,
	})

	if _, err := client.CallTool(context.Background(), "paid_tool", map[string]interface{}{}); err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if len(caller.timeouts) != 3 {
		t.Fatalf("expected 3 tool calls (unpaid, paid, corrective retry), got %d", len(caller.timeouts))
	}

	retryTimeout := caller.timeouts[2]
	if retryTimeout > maxTimeout+2*time.Second {
		t.Fatalf("corrective retry timeout %v exceeded configured MaxRequestTimeout %v", retryTimeout, maxTimeout)
	}
}
