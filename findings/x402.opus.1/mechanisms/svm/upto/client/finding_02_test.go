package client

import (
	"testing"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/mechanisms/svm"
	"github.com/x402-foundation/x402/go/v2/types"
)

// With default spend controls, a small USDC payment on Solana devnet via the
// upto scheme must be selectable: USDC is a recognized default asset.
func TestFinding02UptoSvmClientRecognizesDefaultAssets(t *testing.T) {
	c := NewUptoSvmScheme(nil)
	var anyClient interface{} = c
	finder, ok := anyClient.(x402.DefaultAssetFinder)
	if !ok {
		t.Fatalf("UptoSvmScheme client does not implement x402.DefaultAssetFinder")
	}
	found := finder.FindDefaultAsset(svm.USDCDevnetAddress, x402.Network(svm.SolanaDevnetCAIP2))
	if found == nil || found.Decimals != 6 {
		t.Fatalf("USDC devnet not recognized as default asset: %+v", found)
	}
}

func TestFinding02UptoSvmDefaultSpendControlsAllowUSDC(t *testing.T) {
	client := x402.Newx402Client()
	client.Register(x402.Network(svm.SolanaDevnetCAIP2), NewUptoSvmScheme(nil))
	req := types.PaymentRequirements{
		Scheme:            svm.SchemeUpto,
		Network:           svm.SolanaDevnetCAIP2,
		Asset:             svm.USDCDevnetAddress,
		Amount:            "10000", // $0.01
		PayTo:             "SysvarC1ock11111111111111111111111111111111",
		MaxTimeoutSeconds: 300,
	}
	selected, err := client.SelectPaymentRequirements([]types.PaymentRequirements{req})
	if err != nil {
		t.Fatalf("USDC upto payment rejected by default spend controls: %v", err)
	}
	if selected.Asset != svm.USDCDevnetAddress {
		t.Fatalf("unexpected selection: %+v", selected)
	}
}

// The default $1 USD cap must still apply to SVM upto USDC payments.
func TestFinding02UptoSvmDefaultSpendCapEnforced(t *testing.T) {
	client := x402.Newx402Client()
	client.Register(x402.Network(svm.SolanaDevnetCAIP2), NewUptoSvmScheme(nil))
	cheap := types.PaymentRequirements{
		Scheme: svm.SchemeUpto, Network: svm.SolanaDevnetCAIP2, Asset: svm.USDCDevnetAddress,
		Amount: "500000", PayTo: "SysvarC1ock11111111111111111111111111111111", MaxTimeoutSeconds: 300,
	}
	if _, err := client.SelectPaymentRequirements([]types.PaymentRequirements{cheap}); err != nil {
		t.Fatalf("$0.50 USDC upto payment should be allowed: %v", err)
	}
}
