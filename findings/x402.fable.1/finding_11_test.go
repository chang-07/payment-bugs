package x402

import (
	"context"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

type finding11Facilitator struct{}

func (finding11Facilitator) Verify(context.Context, []byte, []byte) (*VerifyResponse, error) {
	return &VerifyResponse{IsValid: true}, nil
}

func (finding11Facilitator) Settle(context.Context, []byte, []byte) (*SettleResponse, error) {
	return &SettleResponse{Success: true, Network: "eip155:8453"}, nil
}

func (finding11Facilitator) GetSupported(context.Context) (SupportedResponse, error) {
	return SupportedResponse{
		Kinds: []SupportedKind{{
			X402Version: 2,
			Scheme:      "exact",
			Network:     "eip155:8453",
		}},
		Extensions: []string{},
		Signers:    map[string][]string{},
	}, nil
}

type finding11Scheme struct{}

func (finding11Scheme) Scheme() string                     { return "exact" }
func (finding11Scheme) DefaultAssetTransferMethod() string { return SDKDefaultAssetTransferMethod }
func (finding11Scheme) PaymentFlows() map[string]PaymentFlowConfig {
	return map[string]PaymentFlowConfig{
		SDKDefaultAssetTransferMethod: {
			Supported: []PaymentFlowName{PaymentFlowAuthorization},
			Default:   PaymentFlowAuthorization,
		},
	}
}
func (finding11Scheme) ParsePrice(Price, Network) (AssetAmount, error) {
	return AssetAmount{Asset: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000"}, nil
}
func (finding11Scheme) EnhancePaymentRequirements(
	_ context.Context,
	requirements types.PaymentRequirements,
	_ types.SupportedKind,
	_ []string,
) (types.PaymentRequirements, error) {
	return requirements, nil
}

func finding11Config() ResourceConfig {
	return ResourceConfig{
		Scheme:  "exact",
		PayTo:   "0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
		Price:   "$0.001",
		Network: "eip155:8453",
	}
}

// Scheme servers may be registered for a whole CAIP-2 family with a wildcard
// network ("eip155:*" registers one EVM scheme server for every EVM chain;
// the middleware docs show exactly this). A route that charges on a concrete
// chain of that family (eip155:8453) must then get payment requirements built
// by that scheme server. The resource server looks the scheme up by the exact
// network string only, so a wildcard registration is never found and no
// requirements can be produced.
func TestFinding11_WildcardRegisteredSchemeServerBuildsRequirements(t *testing.T) {
	// Sanity: with an exact-network registration the requirements are built.
	exact := Newx402ResourceServer(
		WithFacilitatorClient(finding11Facilitator{}),
		WithSchemeServer("eip155:8453", finding11Scheme{}),
	)
	if err := exact.Initialize(context.Background()); err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	baseline, err := exact.BuildPaymentRequirementsFromConfig(context.Background(), finding11Config())
	if err != nil || len(baseline) != 1 {
		t.Fatalf("baseline exact registration should build 1 requirement, got %v err=%v", baseline, err)
	}

	wildcard := Newx402ResourceServer(
		WithFacilitatorClient(finding11Facilitator{}),
		WithSchemeServer("eip155:*", finding11Scheme{}),
	)
	if err := wildcard.Initialize(context.Background()); err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	requirements, err := wildcard.BuildPaymentRequirementsFromConfig(context.Background(), finding11Config())
	if err != nil {
		t.Fatalf("scheme server registered for eip155:* was not used for eip155:8453: %v", err)
	}
	if len(requirements) != 1 {
		t.Fatalf("expected 1 requirement, got %d", len(requirements))
	}
	if requirements[0].Scheme != "exact" || requirements[0].Network != "eip155:8453" {
		t.Fatalf("unexpected requirement: %+v", requirements[0])
	}
	if requirements[0].Amount != "1000" || requirements[0].Asset != "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913" {
		t.Fatalf("requirement was not priced by the registered scheme server: %+v", requirements[0])
	}
}
