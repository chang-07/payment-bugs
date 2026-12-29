package facilitator

import (
	"context"
	"testing"

	solana "github.com/gagliardetto/solana-go"
	computebudget "github.com/gagliardetto/solana-go/programs/compute-budget"
	"github.com/gagliardetto/solana-go/programs/token"

	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

// finding01Signer is a minimal FacilitatorSvmSigner whose simulation always succeeds.
type finding01Signer struct {
	addresses []solana.PublicKey
}

func (m *finding01Signer) GetAddresses(_ context.Context, _ string) []solana.PublicKey {
	return m.addresses
}
func (m *finding01Signer) SignTransaction(_ context.Context, _ *solana.Transaction, _ solana.PublicKey, _ string) error {
	return nil
}
func (m *finding01Signer) SimulateTransaction(_ context.Context, _ *solana.Transaction, _ string, _ *svm.FacilitatorSimulateTransactionOptions) error {
	return nil
}
func (m *finding01Signer) SendTransaction(_ context.Context, _ *solana.Transaction, _ string) (solana.Signature, error) {
	return solana.Signature{}, nil
}
func (m *finding01Signer) ConfirmTransaction(_ context.Context, _ solana.Signature, _ string) error {
	return nil
}

// A seller that sets extra.memo requires the payment transaction to carry
// exactly one Memo instruction with that content. A plain three-instruction
// transaction (ComputeLimit + ComputePrice + TransferChecked) carries no memo
// at all, so it must be rejected.
func TestFinding01_VerifyRejectsMissingMemoWhenExtraMemoRequired(t *testing.T) {
	facilitatorAddr := solana.NewWallet().PublicKey()
	ownerWallet := solana.NewWallet()
	owner := ownerWallet.PublicKey()
	mint := solana.NewWallet().PublicKey()
	payTo := solana.NewWallet().PublicKey()

	sourceATA, _, err := solana.FindAssociatedTokenAddress(owner, mint)
	if err != nil {
		t.Fatal(err)
	}
	destATA, _, err := solana.FindAssociatedTokenAddress(payTo, mint)
	if err != nil {
		t.Fatal(err)
	}

	cuLimit, err := computebudget.NewSetComputeUnitLimitInstructionBuilder().SetUnits(200000).ValidateAndBuild()
	if err != nil {
		t.Fatal(err)
	}
	cuPrice, err := computebudget.NewSetComputeUnitPriceInstructionBuilder().SetMicroLamports(1000).ValidateAndBuild()
	if err != nil {
		t.Fatal(err)
	}
	transferIx, err := token.NewTransferCheckedInstructionBuilder().
		SetAmount(1000).
		SetDecimals(6).
		SetSourceAccount(sourceATA).
		SetMintAccount(mint).
		SetDestinationAccount(destATA).
		SetOwnerAccount(owner).
		ValidateAndBuild()
	if err != nil {
		t.Fatal(err)
	}

	blockhash, err := solana.HashFromBase58("5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF")
	if err != nil {
		t.Fatal(err)
	}

	tx, err := solana.NewTransactionBuilder().
		AddInstruction(cuLimit).
		AddInstruction(cuPrice).
		AddInstruction(transferIx).
		SetRecentBlockHash(blockhash).
		SetFeePayer(facilitatorAddr).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(tx.Message.Instructions) != 3 {
		t.Fatalf("expected a 3-instruction transaction, got %d", len(tx.Message.Instructions))
	}

	// Token owner signs; fee-payer slot stays empty for the facilitator.
	messageBytes, err := tx.Message.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sig, err := ownerWallet.PrivateKey.Sign(messageBytes)
	if err != nil {
		t.Fatal(err)
	}
	tx.Signatures = make([]solana.Signature, tx.Message.Header.NumRequiredSignatures)
	signed := false
	for i, key := range tx.Message.AccountKeys {
		if i < len(tx.Signatures) && key.Equals(owner) {
			tx.Signatures[i] = sig
			signed = true
		}
	}
	if !signed {
		t.Fatal("owner is not a required signer")
	}

	encoded, err := svm.EncodeTransaction(tx)
	if err != nil {
		t.Fatal(err)
	}

	baseRequirements := types.PaymentRequirements{
		Scheme:  svm.SchemeExact,
		Network: svm.SolanaDevnetCAIP2,
		Asset:   mint.String(),
		Amount:  "1000",
		PayTo:   payTo.String(),
		Extra: map[string]interface{}{
			"feePayer": facilitatorAddr.String(),
		},
	}
	payload := types.PaymentPayload{
		X402Version: 2,
		Payload:     (&svm.ExactSvmPayload{Transaction: encoded}).ToMap(),
		Accepted:    baseRequirements,
	}

	scheme := NewExactSvmScheme(&finding01Signer{addresses: []solana.PublicKey{facilitatorAddr}})

	// Sanity: without a memo requirement the payment is valid.
	resp, err := scheme.Verify(context.Background(), payload, baseRequirements, nil)
	if err != nil || resp == nil || !resp.IsValid {
		t.Fatalf("baseline payment should verify, got resp=%v err=%v", resp, err)
	}

	// With extra.memo the same memo-less transaction must be rejected.
	memoRequirements := baseRequirements
	memoRequirements.Extra = map[string]interface{}{
		"feePayer": facilitatorAddr.String(),
		"memo":     "order-12345",
	}
	payload.Accepted = memoRequirements

	resp, err = scheme.Verify(context.Background(), payload, memoRequirements, nil)
	if err == nil && resp != nil && resp.IsValid {
		t.Fatalf("payment without any memo instruction was accepted although requirements.extra.memo=%q is required", "order-12345")
	}
}
