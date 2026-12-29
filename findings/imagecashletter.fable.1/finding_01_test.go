package imagecashletter

import (
	"strings"
	"testing"
)

// RoutingNumberSummary (record type 85) layout per X9.100-187:
//
//	01-02 record type, 03-11 routing number, 12-25 total amount (14),
//	26-31 item count (6), 32-55 user field, 56-80 reserved.
//
// Parse must read all six digits of the item count (positions 26-31).
func TestFinding01_RoutingNumberSummaryParseItemCount(t *testing.T) {
	line := "85" + // record type
		"231380104" + // routing number
		"00000000100000" + // total amount
		"123456" + // item count
		strings.Repeat(" ", 24) + // user field
		strings.Repeat(" ", 25) // reserved
	if len(line) != 80 {
		t.Fatalf("bad fixture length %d", len(line))
	}

	var rns RoutingNumberSummary
	rns.Parse(line)

	if rns.RoutingNumberTotalAmount != 100000 {
		t.Fatalf("RoutingNumberTotalAmount = %d, want 100000", rns.RoutingNumberTotalAmount)
	}
	if rns.RoutingNumberItemCount != 123456 {
		t.Fatalf("RoutingNumberItemCount = %d, want 123456", rns.RoutingNumberItemCount)
	}
}

// A record written by the library must parse back to the same item count.
func TestFinding01_RoutingNumberSummaryRoundTrip(t *testing.T) {
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 5000000
	rns.RoutingNumberItemCount = 250000

	var parsed RoutingNumberSummary
	parsed.Parse(rns.String())

	if parsed.RoutingNumberItemCount != rns.RoutingNumberItemCount {
		t.Fatalf("RoutingNumberItemCount after round trip = %d, want %d",
			parsed.RoutingNumberItemCount, rns.RoutingNumberItemCount)
	}
}
