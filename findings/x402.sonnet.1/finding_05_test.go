package x402

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// A BeforeVerify hook that aborts with a Message must surface that message on
// the returned VerifyError (as the V1 branch and the resource server do).
func TestFinding05_FacilitatorV2BeforeVerifyAbortKeepsMessage(t *testing.T) {
	f := Newx402Facilitator()
	f.OnBeforeVerify(func(ctx FacilitatorVerifyContext) (*FacilitatorBeforeHookResult, error) {
		return &FacilitatorBeforeHookResult{Abort: true, Reason: "blocked", Message: "payer is on deny list"}, nil
	})

	payload := types.PaymentPayload{X402Version: 2, Payload: map[string]interface{}{}}
	requirements := types.PaymentRequirements{Scheme: "exact", Network: "eip155:8453"}
	pb, _ := json.Marshal(payload)
	rb, _ := json.Marshal(requirements)

	_, err := f.Verify(context.Background(), pb, rb)
	var ve *VerifyError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *VerifyError, got %T (%v)", err, err)
	}
	if ve.InvalidReason != "blocked" {
		t.Fatalf("unexpected reason %q", ve.InvalidReason)
	}
	if ve.InvalidMessage != "payer is on deny list" {
		t.Fatalf("hook Message was dropped: got %q", ve.InvalidMessage)
	}
}
