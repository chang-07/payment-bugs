package evm_test

import (
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/eip2612gassponsor"
	"github.com/x402-foundation/x402/go/v2/mechanisms/evm"
)

func TestFinding06_ValidateEip2612PermitAcceptsMaxUint256Deadline(t *testing.T) {
	payer := "0x1111111111111111111111111111111111111111"
	token := "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"

	info := &eip2612gassponsor.Info{
		From:      payer,
		Asset:     token,
		Spender:   evm.PERMIT2Address,
		Amount:    "1000000",
		Nonce:     "0",
		Deadline:  evm.MaxUint256().String(), // standard no-expiry uint256 deadline
		Signature: "0x" + "11" + string(make([]byte, 0)) + "1111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111b",
		Version:   "1",
	}

	if reason := evm.ValidateEip2612PermitForPayment(info, payer, token); reason != "" {
		t.Fatalf("expected MaxUint256 EIP-2612 deadline to be valid, got rejection reason %q", reason)
	}
}
