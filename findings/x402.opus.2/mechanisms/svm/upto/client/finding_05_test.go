package client

import (
	"context"
	"testing"

	solana "github.com/gagliardetto/solana-go"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

type f05Signer struct{ key solana.PrivateKey }

func (s *f05Signer) Address() solana.PublicKey                                  { return s.key.PublicKey() }
func (s *f05Signer) SignTransaction(context.Context, *solana.Transaction) error { return nil }

// With default client spend controls, a $0.10 USDC upto payment on Solana
// (USDC is a recognized default asset, well under the default $1 cap) must be
// selectable, just like the same payment with the exact scheme.
func TestFinding05_UptoSvmUSDCPassesDefaultSpendControls(t *testing.T) {
	network := x402.Network(svm.SolanaDevnetCAIP2)
	client := x402.Newx402Client()
	client.Register(network, NewUptoSvmScheme(&f05Signer{key: solana.NewWallet().PrivateKey}))

	req := types.PaymentRequirements{
		Scheme:            svm.SchemeUpto,
		Network:           string(network),
		Asset:             svm.USDCDevnetAddress,
		Amount:            "100000",
		PayTo:             solana.NewWallet().PublicKey().String(),
		MaxTimeoutSeconds: 60,
	}
	selected, err := client.SelectPaymentRequirements([]types.PaymentRequirements{req})
	if err != nil {
		t.Fatalf("USDC upto requirement rejected by default spend controls: %v", err)
	}
	if selected.Asset != svm.USDCDevnetAddress || selected.Amount != "100000" {
		t.Fatalf("unexpected selection: %+v", selected)
	}
}

// The default USD cap must still apply to SVM upto (a $5 USDC max is over the $1 default).
func TestFinding05_UptoSvmUSDCOverDefaultCapRejected(t *testing.T) {
	network := x402.Network(svm.SolanaDevnetCAIP2)
	client := x402.Newx402Client(x402.WithSpendControls(x402.SpendControls{AllowAnyAsset: true}))
	client.Register(network, NewUptoSvmScheme(&f05Signer{key: solana.NewWallet().PrivateKey}))

	req := types.PaymentRequirements{
		Scheme:            svm.SchemeUpto,
		Network:           string(network),
		Asset:             svm.USDCDevnetAddress,
		Amount:            "5000000",
		PayTo:             solana.NewWallet().PublicKey().String(),
		MaxTimeoutSeconds: 60,
	}
	if _, err := client.SelectPaymentRequirements([]types.PaymentRequirements{req}); err == nil {
		t.Fatal("expected $5 USDC upto requirement to exceed the default $1 USD cap")
	}
}
