package client_test

import (
	"testing"

	solana "github.com/gagliardetto/solana-go"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	uptoclient "github.com/x402-foundation/x402/go/v2/mechanisms/svm/upto/client"
	svmsigners "github.com/x402-foundation/x402/go/v2/signers/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

func TestFinding22_UptoSvmClientImplementsDefaultAssetFinderUnderDefaultSpendControls(t *testing.T) {
	payerKey := solana.NewWallet().PrivateKey
	signer, err := svmsigners.NewClientSignerFromPrivateKey(payerKey.String())
	if err != nil {
		t.Fatalf("new signer: %v", err)
	}

	// Default x402Client enables SpendControls (default-asset allowlist + $10 cap).
	// Registering UptoSvmScheme must allow selecting a $0.01 USDC requirement on Solana.
	client := x402.Newx402Client().
		Register("solana:*", uptoclient.NewUptoSvmScheme(signer))

	req := types.PaymentRequirements{
		Scheme:            svm.SchemeUpto,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             svm.USDCDevnetAddress,
		Amount:            "10000", // $0.01 USDC — well within default $10 cap
		PayTo:             solana.NewWallet().PublicKey().String(),
		MaxTimeoutSeconds: 60,
		Extra: map[string]interface{}{
			"feePayer":           solana.NewWallet().PublicKey().String(),
			"receiverAuthorizer": solana.NewWallet().PublicKey().String(),
			"withdrawDelay":      900,
		},
	}

	selected, err := client.SelectPaymentRequirements([]types.PaymentRequirements{req})
	if err != nil {
		t.Fatalf("default x402Client rejected valid $0.01 USDC SVM upto requirement because UptoSvmScheme lacks FindDefaultAsset: %v", err)
	}
	if selected.Scheme != svm.SchemeUpto || selected.Asset != svm.USDCDevnetAddress {
		t.Fatalf("unexpected selected requirement: %+v", selected)
	}
}
