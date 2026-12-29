package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

func finding03Bytes(t *testing.T) ([]byte, []byte) {
	t.Helper()
	req := types.PaymentRequirements{
		Scheme: "exact", Network: "eip155:8453", Asset: "0xasset", Amount: "1000", PayTo: "0xpayto",
	}
	payload := types.PaymentPayload{X402Version: 2, Accepted: req, Payload: map[string]interface{}{"a": "b"}}
	pb, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	rb, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return pb, rb
}

// A v2 BeforeVerify abort must carry the hook's message, like the v1 path does.
func TestFinding03FacilitatorV2VerifyAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeVerify(func(FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked_payer", Message: "payer is sanctioned"}, nil
	})
	pb, rb := finding03Bytes(t)
	_, err := f.Verify(context.Background(), pb, rb)
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected VerifyError, got %v", err)
	}
	if ve.InvalidReason != "blocked_payer" {
		t.Fatalf("reason = %q", ve.InvalidReason)
	}
	if ve.InvalidMessage != "payer is sanctioned" {
		t.Fatalf("abort message lost: InvalidMessage = %q", ve.InvalidMessage)
	}
}

// A v2 BeforeSettle abort must carry the hook's message, like the v1 path does.
func TestFinding03FacilitatorV2SettleAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeSettle(func(FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked_payer", Message: "payer is sanctioned"}, nil
	})
	pb, rb := finding03Bytes(t)
	_, err := f.Settle(context.Background(), pb, rb)
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected SettleError, got %v", err)
	}
	if se.ErrorReason != "blocked_payer" {
		t.Fatalf("reason = %q", se.ErrorReason)
	}
	if se.ErrorMessage != "payer is sanctioned" {
		t.Fatalf("abort message lost: ErrorMessage = %q", se.ErrorMessage)
	}
}
