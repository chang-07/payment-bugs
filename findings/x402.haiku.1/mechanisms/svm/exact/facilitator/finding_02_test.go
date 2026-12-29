package facilitator

import (
	"context"
	"testing"

	solana "github.com/gagliardetto/solana-go"
	"github.com/stretchr/testify/require"

	x402 "github.com/x402-foundation/x402/go/v2"
)

// When the server requires a specific memo (extra.memo), a transaction with no
// memo instruction must be rejected. The three-instruction layout (compute
// limit, compute price, transfer) has no memo at all, so the requirement must
// still be enforced there.
func TestFinding02MemoRequiredOnThreeInstructionTransaction(t *testing.T) {
	f := buildExactFixture(t)
	require.Len(t, f.tx.Message.Instructions, 3)

	requirements := f.requirements
	requirements.Extra = map[string]interface{}{
		"feePayer": f.facilitatorAddr.String(),
		"memo":     "order-123",
	}
	payload := f.payload
	payload.Accepted = requirements

	signer := &mockExactSvmSigner{addresses: []solana.PublicKey{f.facilitatorAddr}}
	scheme := NewExactSvmScheme(signer)
	resp, err := scheme.Verify(context.Background(), payload, requirements, nil)
	if err == nil {
		t.Fatalf("Verify accepted a transaction without the required memo: %+v", resp)
	}
	var ve *x402.VerifyError
	require.ErrorAs(t, err, &ve)
}
