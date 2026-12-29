package imagecashletter

import (
	"strings"
	"testing"
)

// Finding 03: RoutingNumberSummary.Parse reads Routing Number Item Count
// (positions 26-31, 6 digits) from record[26:31], dropping the first digit.
// Large item counts are truncated and parse/format no longer round-trips.
func TestFinding03RoutingNumberSummaryItemCount(t *testing.T) {
	line := "85231380104" + "00000000100000" + "123456" + strings.Repeat(" ", 24) + strings.Repeat(" ", 25)
	if len(line) != 80 {
		t.Fatalf("bad test line length %d", len(line))
	}
	rns := NewRoutingNumberSummary()
	rns.Parse(line)
	if rns.RoutingNumberItemCount != 123456 {
		t.Errorf("RoutingNumberItemCount = %d, want 123456", rns.RoutingNumberItemCount)
	}
	if rns.String() != line {
		t.Errorf("round trip mismatch:\n got %q\nwant %q", rns.String(), line)
	}
}
