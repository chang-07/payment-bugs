package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// A BeforeSettle hook that aborts with a Message must surface that message on
// the returned SettleError (as the V1 branch and the resource server do).
func TestFinding06_FacilitatorV2BeforeSettleAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeSettle(func(ctx FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "gas_too_high", Message: "gas price 500 gwei exceeds cap"}, nil
	})

	payload := types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}}
	requirements := types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"}
	pb, _ := json.Marshal(payload)
	rb, _ := json.Marshal(requirements)

	_, err := f.Settle(context.Background(), pb, rb)
	var se *SettleError
	if !errors.As(err, &se) {
		t.Fatalf("expected *SettleError, got %T (%v)", err, err)
	}
	if se.ErrorReason != "gas_too_high" {
		t.Fatalf("unexpected reason %q", se.ErrorReason)
	}
	if se.ErrorMessage != "gas price 500 gwei exceeds cap" {
		t.Fatalf("hook Message was dropped: got %q", se.ErrorMessage)
	}
}
