package imagecashletter

import "testing"

// Finding 01: RoutingNumberSummary.Parse reads the RoutingNumberItemCount from
// record[26:31] (5 bytes) while the record stores it at positions 26-31 of the
// 80-byte record (0-based offset 25, 6 bytes). The count is therefore
// truncated and shifted.
func TestFinding01RoutingNumberSummaryItemCountRoundTrip(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "121042882"
	rns.RoutingNumberTotalAmount = 5000
	rns.RoutingNumberItemCount = 123456

	line := rns.String()
	if len(line) != 80 {
		t.Fatalf("precondition: RoutingNumberSummary line length = %d, want 80", len(line))
	}

	parsed := NewRoutingNumberSummary()
	parsed.Parse(line)

	if parsed.RoutingNumberItemCount != 123456 {
		t.Errorf("RoutingNumberItemCount after round trip = %d, want 123456", parsed.RoutingNumberItemCount)
	}
	if parsed.RoutingNumberTotalAmount != 5000 {
		t.Errorf("RoutingNumberTotalAmount after round trip = %d, want 5000", parsed.RoutingNumberTotalAmount)
	}
}
