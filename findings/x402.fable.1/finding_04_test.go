package x402

import (
	"context"
	"testing"

	"github.com/x402-foundation/x402/go/v2/types"
)

// finding04Facilitator is a FacilitatorClient advertising one kind with a
// facilitator-specific extra (like the SVM feePayer).
type finding04Facilitator struct {
	feePayer string
}

func (f *finding04Facilitator) Verify(context.Context, []byte, []byte) (*VerifyResponse, error) {
	return &VerifyResponse{IsValid: true}, nil
}

func (f *finding04Facilitator) Settle(context.Context, []byte, []byte) (*SettleResponse, error) {
	return &SettleResponse{Success: true, Network: "solana:EtWTRABZaYq6iMfeYKouRu166VU2xqa1"}, nil
}

func (f *finding04Facilitator) GetSupported(context.Context) (SupportedResponse, error) {
	return SupportedResponse{
		Kinds: []SupportedKind{{
			X402Version: 2,
			Scheme:      "exact",
			Network:     "solana:EtWTRABZaYq6iMfeYKouRu166VU2xqa1",
			Extra:       map[string]interface{}{"feePayer": f.feePayer},
		}},
		Extensions: []string{},
		Signers:    map[string][]string{},
	}, nil
}

// finding04Scheme copies supportedKind.extra.feePayer into the requirements,
// exactly like the SVM exact server scheme does.
type finding04Scheme struct{}

func (finding04Scheme) Scheme() string                     { return "exact" }
func (finding04Scheme) DefaultAssetTransferMethod() string { return SDKDefaultAssetTransferMethod }
func (finding04Scheme) PaymentFlows() map[string]PaymentFlowConfig {
	return map[string]PaymentFlowConfig{
		SDKDefaultAssetTransferMethod: {
			Supported: []PaymentFlowName{PaymentFlowAuthorization},
			Default:   PaymentFlowAuthorization,
		},
	}
}
func (finding04Scheme) ParsePrice(Price, Network) (AssetAmount, error) {
	return AssetAmount{Asset: "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU", Amount: "1000"}, nil
}
func (finding04Scheme) EnhancePaymentRequirements(
	_ context.Context,
	requirements types.PaymentRequirements,
	supportedKind types.SupportedKind,
	_ []string,
) (types.PaymentRequirements, error) {
	if requirements.Extra == nil {
		requirements.Extra = map[string]interface{}{}
	}
	if feePayer, ok := supportedKind.Extra["feePayer"]; ok {
		requirements.Extra["feePayer"] = feePayer
	}
	return requirements, nil
}

// When two facilitators support the same scheme/network, the first registered
// one handles verify and settle ("precedence to earlier clients"). The payment
// requirements must therefore be built from that same facilitator's supported
// kind — otherwise the client is told to use a fee payer the verifying
// facilitator does not manage and every payment is rejected.
func TestFinding04_RequirementsUseSupportedKindOfTheFacilitatorThatSettles(t *testing.T) {
	const network = Network("solana:EtWTRABZaYq6iMfeYKouRu166VU2xqa1")

	for i := 0; i < 200; i++ {
		first := &finding04Facilitator{feePayer: "FeePayerOfFirstFacilitator"}
		second := &finding04Facilitator{feePayer: "FeePayerOfSecondFacilitator"}

		server := Newx402ResourceServer(
			WithFacilitatorClient(first),
			WithFacilitatorClient(second),
			WithSchemeServer(network, finding04Scheme{}),
		)
		if err := server.Initialize(context.Background()); err != nil {
			t.Fatalf("Initialize failed: %v", err)
		}

		requirements, err := server.BuildPaymentRequirementsFromConfig(context.Background(), ResourceConfig{
			Scheme:  "exact",
			PayTo:   "2wKupLR9q6wXYppw8Gr2NvWxKBUqm4PPJKkQfoxHDBg4",
			Price:   "$0.001",
			Network: network,
		})
		if err != nil {
			t.Fatalf("BuildPaymentRequirementsFromConfig failed: %v", err)
		}
		if len(requirements) != 1 {
			t.Fatalf("expected 1 requirement, got %d", len(requirements))
		}

		if got := requirements[0].Extra["feePayer"]; got != "FeePayerOfFirstFacilitator" {
			t.Fatalf("iteration %d: requirements advertise feePayer %v, but verify/settle go to the first facilitator (feePayer %q)",
				i, got, "FeePayerOfFirstFacilitator")
		}
	}
}
