package buildercode_test

import (
	"testing"

	"github.com/x402-foundation/x402/go/v2/extensions/buildercode"
)

func TestFinding23_ParseBuilderCodeSuffixDoesNotPanicOnInvalidHexLength(t *testing.T) {
	// Malformed calldata whose 2-byte CBOR length field ("zzzz") is invalid hex
	// immediately before Schema 2 ID ("02") and ERC_8021_MARKER.
	malformed := "0xzzzz02" + buildercode.ERC_8021_MARKER

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ParseBuilderCodeSuffixFromCalldata panicked on invalid hex length field: %v", r)
		}
	}()

	data, ok := buildercode.ParseBuilderCodeSuffixFromCalldata(malformed)
	if ok || data != nil {
		t.Fatalf("expected (nil, false) for malformed calldata, got (%+v, %v)", data, ok)
	}
}
