package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

func TestFinding01_V2AbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeVerify(func(ctx FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked", Message: "details here"}, nil
	})
	f.OnBeforeSettle(func(ctx FacilitatorSettleContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked", Message: "details here"}, nil
	})
	pb, _ := json.Marshal(types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}})
	rb, _ := json.Marshal(types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"})

	_, err := f.Verify(context.Background(), pb, rb)
	var ve *VerifyError
	if !errors.As(err, &ve) || ve.InvalidMessage != "details here" {
		t.Errorf("verify abort message lost: %#v", err)
	}
	_, err = f.Settle(context.Background(), pb, rb)
	var se *SettleError
	if !errors.As(err, &se) || se.ErrorMessage != "details here" {
		t.Errorf("settle abort message lost: %#v", err)
	}
}
