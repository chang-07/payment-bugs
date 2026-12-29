package x402_test

import (
	"context"
	"testing"

	x402 "github.com/x402-foundation/x402/go/v2"
	"github.com/x402-foundation/x402/go/v2/types"
)

type finding01ClientScheme struct {
	scheme string
}

func (s *finding01ClientScheme) Scheme() string { return s.scheme }

func (s *finding01ClientScheme) FindDefaultAsset(asset string, network x402.Network) *x402.DefaultAsset {
	return &x402.DefaultAsset{Asset: asset, Decimals: 6, Symbol: "USDC"}
}

func (s *finding01ClientScheme) CreatePaymentPayload(
	_ context.Context,
	requirements types.PaymentRequirements,
	_ x402.PaymentPayloadContext,
) (types.PaymentPayload, error) {
	return types.PaymentPayload{
		X402Version: 2,
		Payload:     map[string]interface{}{"scheme": s.scheme, "network": requirements.Network},
	}, nil
}

func TestFinding01_WildcardSchemeLookupNotShadowedByExactNetwork(t *testing.T) {
	// Register "upto" on exact network "eip155:8453" and "exact" on wildcard "eip155:*".
	// Selecting or creating an "exact" payment on "eip155:8453" must still find the
	// wildcard-registered "exact" scheme instead of failing on the exact network map hit.
	client := x402.Newx402Client().
		Register("eip155:8453", &finding01ClientScheme{scheme: "upto"}).
		Register("eip155:*", &finding01ClientScheme{scheme: "exact"})

	req := types.PaymentRequirements{
		Scheme:            "exact",
		Network:           "eip155:8453",
		Asset:             "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
		Amount:            "1000000",
		PayTo:             "0x1111111111111111111111111111111111111111",
		MaxTimeoutSeconds: 60,
	}

	selected, err := client.SelectPaymentRequirements([]types.PaymentRequirements{req})
	if err != nil {
		t.Fatalf("SelectPaymentRequirements failed when wildcard scheme should match: %v", err)
	}
	if selected.Scheme != "exact" || selected.Network != "eip155:8453" {
		t.Fatalf("unexpected selected requirement: %+v", selected)
	}

	payload, err := client.CreatePaymentPayload(context.Background(), req, nil, nil)
	if err != nil {
		t.Fatalf("CreatePaymentPayload failed when wildcard scheme should match: %v", err)
	}
	if payload.Accepted.Scheme != "exact" {
		t.Fatalf("expected accepted scheme %q, got %q", "exact", payload.Accepted.Scheme)
	}
}
