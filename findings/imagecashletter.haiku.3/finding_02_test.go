package imagecashletter

import "testing"

// The RoutingNumberItemCount occupies record positions 26-31 (six digits).
// Parse must read all six digits, not only the last five.
func TestFinding02RoutingNumberItemCountRoundTrip(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 123456
	line := rns.String()
	if len(line) != 80 {
		t.Fatalf("record length = %d, want 80", len(line))
	}
	if got := line[25:31]; got != "123456" {
		t.Fatalf("item count field at positions 26-31 = %q, want %q", got, "123456")
	}
	parsed := NewRoutingNumberSummary()
	parsed.Parse(line)
	if parsed.RoutingNumberItemCount != 123456 {
		t.Errorf("parsed RoutingNumberItemCount = %d, want 123456", parsed.RoutingNumberItemCount)
	}
}
