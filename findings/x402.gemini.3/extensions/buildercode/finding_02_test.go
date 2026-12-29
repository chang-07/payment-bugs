package buildercode

import "testing"

func TestFinding02_ParseBuilderCodeSuffixMalformedLengthNoPanic(t *testing.T) {
	// Malformed 2-byte length ("zzzz") before schema ID 0x02 and ERC-8021 marker.
	// parseHexInt("zzzz") returns -1, which causes suffixStart > markerPos-6 and
	// must return (nil, false) rather than panicking with slice bounds out of range.
	malformed := "0xzzzz02" + ERC_8021_MARKER

	data, ok := ParseBuilderCodeSuffixFromCalldata(malformed)
	if ok || data != nil {
		t.Fatalf("expected (nil, false) for malformed calldata, got (%+v, %v)", data, ok)
	}
}
