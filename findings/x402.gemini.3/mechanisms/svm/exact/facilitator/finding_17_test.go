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

type finding17FacilitatorSigner struct {
	addresses []solana.PublicKey
}

func (m *finding17FacilitatorSigner) GetAddresses(context.Context, string) []solana.PublicKey {
	return m.addresses
}
func (m *finding17FacilitatorSigner) SignTransaction(context.Context, *solana.Transaction, solana.PublicKey, string) error {
	return nil
}
func (m *finding17FacilitatorSigner) SimulateTransaction(context.Context, *solana.Transaction, string, *svm.FacilitatorSimulateTransactionOptions) error {
	return nil
}
func (m *finding17FacilitatorSigner) SendTransaction(context.Context, *solana.Transaction, string) (solana.Signature, error) {
	return solana.Signature{}, nil
}
func (m *finding17FacilitatorSigner) ConfirmTransaction(context.Context, solana.Signature, string) error {
	return nil
}

func TestFinding17_VerifyRejects3InstructionTxWhenMemoRequired(t *testing.T) {
	feePayer := solana.NewWallet().PublicKey()
	ownerWallet := solana.NewWallet()
	owner := ownerWallet.PublicKey()
	mint := solana.NewWallet().PublicKey()
	payTo := solana.NewWallet().PublicKey()

	sourceATA, _, err := solana.FindAssociatedTokenAddress(owner, mint)
	if err != nil {
		t.Fatalf("FindAssociatedTokenAddress(source): %v", err)
	}
	destATA, _, err := solana.FindAssociatedTokenAddress(payTo, mint)
	if err != nil {
		t.Fatalf("FindAssociatedTokenAddress(dest): %v", err)
	}

	cuLimit, err := computebudget.NewSetComputeUnitLimitInstructionBuilder().SetUnits(200000).ValidateAndBuild()
	if err != nil {
		t.Fatalf("cuLimit: %v", err)
	}
	cuPrice, err := computebudget.NewSetComputeUnitPriceInstructionBuilder().SetMicroLamports(1000).ValidateAndBuild()
	if err != nil {
		t.Fatalf("cuPrice: %v", err)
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
		t.Fatalf("transferIx: %v", err)
	}

	// Build a 3-instruction transaction (no Memo instruction at all).
	blockhash, err := solana.HashFromBase58("5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF")
	if err != nil {
		t.Fatalf("blockhash: %v", err)
	}
	tx, err := solana.NewTransactionBuilder().
		AddInstruction(cuLimit).
		AddInstruction(cuPrice).
		AddInstruction(transferIx).
		SetRecentBlockHash(blockhash).
		SetFeePayer(feePayer).
		Build()
	if err != nil {
		t.Fatalf("Build tx: %v", err)
	}

	msgBytes, err := tx.Message.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	sig, err := ownerWallet.PrivateKey.Sign(msgBytes)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	ownerIdx, err := tx.GetAccountIndex(owner)
	if err != nil {
		t.Fatalf("GetAccountIndex: %v", err)
	}
	tx.Signatures = make([]solana.Signature, tx.Message.Header.NumRequiredSignatures)
	tx.Signatures[ownerIdx] = sig

	encodedTx, err := svm.EncodeTransaction(tx)
	if err != nil {
		t.Fatalf("EncodeTransaction: %v", err)
	}

	reqs := types.PaymentRequirements{
		Scheme:            svm.SchemeExact,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             mint.String(),
		Amount:            "1000",
		PayTo:             payTo.String(),
		MaxTimeoutSeconds: 300,
		Extra: map[string]interface{}{
			"feePayer": feePayer.String(),
			"memo":     "required-invoice-98765",
		},
	}

	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted:    reqs,
		Payload: (&svm.ExactSvmPayload{
			Transaction: encodedTx,
		}).ToMap(),
	}

	scheme := NewExactSvmScheme(&finding17FacilitatorSigner{addresses: []solana.PublicKey{feePayer}})
	resp, err := scheme.Verify(context.Background(), payload, reqs, nil)
	if err == nil && resp != nil && resp.IsValid {
		t.Fatalf("Verify accepted a 3-instruction transaction without any Memo instruction even though requirements.Extra[\"memo\"]=%q was required", reqs.Extra["memo"])
	}
}
