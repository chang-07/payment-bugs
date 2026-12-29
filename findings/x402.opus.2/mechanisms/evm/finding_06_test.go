package evm

import (
	"math/big"
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
)

// EIP-2612 deadlines are uint256. A deadline far in the future (e.g. the
// common "never expires" value MaxUint256, or anything >= 2^63) must not be
// reported as expired.
func f06Info(deadline string) *eip2612gassponsor.Info {
	return &eip2612gassponsor.Info{
		From:      "0x857b06519E91e3A54538791bDbb0E22373e36b66",
		Asset:     "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Spender:   PERMIT2Address,
		Amount:    "115792089237316195423570985008687907853269984665640564039457584007913129639935",
		Nonce:     "0",
		Deadline:  deadline,
		Signature: "0x2d6a7588d6acca505cbf0d9a4a227e0c52c6c34008c8e8986a1283259764173608a2ce6496642e377d6da8dbbf5836e9bd15092f9ecab05ded3d6293af148b571c",
		Version:   "1",
	}
}

func TestFinding06_Eip2612MaxUint256DeadlineAccepted(t *testing.T) {
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()
	info := f06Info(maxUint)
	if got := ValidateEip2612PermitForPayment(info, info.From, info.Asset); got != "" {
		t.Fatalf("far-future (MaxUint256) deadline rejected: %q", got)
	}
}

func TestFinding06_Eip2612Deadline2Pow63Accepted(t *testing.T) {
	d := new(big.Int).Lsh(big.NewInt(1), 63).String()
	info := f06Info(d)
	if got := ValidateEip2612PermitForPayment(info, info.From, info.Asset); got != "" {
		t.Fatalf("far-future (2^63) deadline rejected: %q", got)
	}
}

func TestFinding06_Eip2612PastDeadlineStillRejected(t *testing.T) {
	info := f06Info("1")
	if got := ValidateEip2612PermitForPayment(info, info.From, info.Asset); got == "" {
		t.Fatalf("expired deadline accepted")
	}
}
