package evm

import (
	"strings"
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
)

func TestFinding12_ValidateEip2612PermitAcceptsMaxUint256Deadline(t *testing.T) {
	payer := "0x1111111111111111111111111111111111111111"
	token := "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"
	info := &eip2612gassponsor.Info{
		From:      payer,
		Asset:     token,
		Spender:   PERMIT2Address,
		Amount:    MaxUint256().String(),
		Nonce:     "0",
		Deadline:  MaxUint256().String(),
		Signature: "0x" + strings.Repeat("ab", 65),
		Version:   "1",
	}

	if reason := ValidateEip2612PermitForPayment(info, payer, token); reason != "" {
		t.Fatalf("ValidateEip2612PermitForPayment rejected standard uint256 max deadline (%s) with reason %q", info.Deadline, reason)
	}
}
