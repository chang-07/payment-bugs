package facilitator_test

import (
	"context"
	"testing"

	solana "github.com/gagliardetto/solana-go"
	computebudget "github.com/gagliardetto/solana-go/programs/compute-budget"
	"github.com/gagliardetto/solana-go/programs/token"

	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	exactfacilitator "github.com/x402-foundation/x402/go/v2/mechanisms/svm/exact/facilitator"
	svmsigners "github.com/x402-foundation/x402/go/v2/signers/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding15FacilitatorSigner struct {
	feePayer solana.PublicKey
}

func (s *finding15FacilitatorSigner) GetAddresses(context.Context, string) []solana.PublicKey {
	return []solana.PublicKey{s.feePayer}
}
func (s *finding15FacilitatorSigner) SignTransaction(context.Context, *solana.Transaction, solana.PublicKey, string) error {
	return nil
}
func (s *finding15FacilitatorSigner) SimulateTransaction(context.Context, *solana.Transaction, string, *svm.FacilitatorSimulateTransactionOptions) error {
	return nil
}
func (s *finding15FacilitatorSigner) SendTransaction(context.Context, *solana.Transaction, string) (solana.Signature, error) {
	return solana.Signature{}, nil
}
func (s *finding15FacilitatorSigner) ConfirmTransaction(context.Context, solana.Signature, string) error {
	return nil
}

func TestFinding15_ExactSvmFacilitatorRejects3InstructionTxMissingRequiredMemo(t *testing.T) {
	payerKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate payer key: %v", err)
	}
	feePayerKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate feePayer key: %v", err)
	}
	payToKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate payTo key: %v", err)
	}
	mintKey, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatalf("generate mint key: %v", err)
	}

	sourceATA, _, err := solana.FindAssociatedTokenAddress(payerKey.PublicKey(), mintKey.PublicKey())
	if err != nil {
		t.Fatalf("source ATA: %v", err)
	}
	destATA, _, err := solana.FindAssociatedTokenAddress(payToKey.PublicKey(), mintKey.PublicKey())
	if err != nil {
		t.Fatalf("dest ATA: %v", err)
	}

	cuLimit, err := computebudget.NewSetComputeUnitLimitInstructionBuilder().SetUnits(20_000).ValidateAndBuild()
	if err != nil {
		t.Fatalf("cuLimit: %v", err)
	}
	cuPrice, err := computebudget.NewSetComputeUnitPriceInstructionBuilder().SetMicroLamports(1).ValidateAndBuild()
	if err != nil {
		t.Fatalf("cuPrice: %v", err)
	}
	transferIx, err := token.NewTransferCheckedInstructionBuilder().
		SetAmount(1000).
		SetDecimals(6).
		SetSourceAccount(sourceATA).
		SetMintAccount(mintKey.PublicKey()).
		SetDestinationAccount(destATA).
		SetOwnerAccount(payerKey.PublicKey()).
		ValidateAndBuild()
	if err != nil {
		t.Fatalf("transferIx: %v", err)
	}

	// Build a 3-instruction transaction (NO Memo instruction at all!).
	tx, err := solana.NewTransactionBuilder().
		AddInstruction(cuLimit).
		AddInstruction(cuPrice).
		AddInstruction(transferIx).
		SetRecentBlockHash(solana.MustHashFromBase58("5Tx8F3jgSHx21CbtjwmdaKPLM5tWmreWAnPrbqHomSJF")).
		SetFeePayer(feePayerKey.PublicKey()).
		Build()
	if err != nil {
		t.Fatalf("build tx: %v", err)
	}
	tx.Message.SetVersion(solana.MessageVersionV0)

	clientSigner, err := svmsigners.NewClientSignerFromPrivateKey(payerKey.String())
	if err != nil {
		t.Fatalf("client signer: %v", err)
	}
	if err := clientSigner.SignTransaction(context.Background(), tx); err != nil {
		t.Fatalf("sign tx: %v", err)
	}
	txB64, err := svm.EncodeTransaction(tx)
	if err != nil {
		t.Fatalf("encode tx: %v", err)
	}

	req := types.PaymentRequirements{
		Scheme:  svm.SchemeExact,
		Network: svm.SolanaDevnetCAIP2,
		Asset:   mintKey.PublicKey().String(),
		Amount:  "1000",
		PayTo:   payToKey.PublicKey().String(),
		Extra: map[string]interface{}{
			"feePayer": feePayerKey.PublicKey().String(),
			"memo":     "order-12345", // Seller requires a specific memo!
		},
	}
	payload := types.PaymentPayload{
		X402Version: 2,
		Accepted:    req,
		Payload:     map[string]interface{}{"transaction": txB64},
	}

	scheme := exactfacilitator.NewExactSvmScheme(&finding15FacilitatorSigner{feePayer: feePayerKey.PublicKey()})
	resp, err := scheme.Verify(context.Background(), payload, req, nil)
	if err == nil && resp != nil && resp.IsValid {
		t.Fatal("expected Verify to reject a 3-instruction transaction that omits the required extra.memo, but it returned IsValid=true")
	}
}
