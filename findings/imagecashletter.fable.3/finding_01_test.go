package imagecashletter

import (
	"strings"
	"testing"
)

// Finding 01: RoutingNumberSummary.Parse reads RoutingNumberItemCount from the wrong columns.
//
// The Routing Number Summary record (type 85) carries the item count in positions 26-31
// (six digits). Parse must return the same six digit count that String wrote.
func TestFinding01_RoutingNumberSummaryItemCountSixDigits(t *testing.T) {
	// 01-02 record type, 03-11 routing number, 12-25 total amount, 26-31 item count,
	// 32-55 user field, 56-80 reserved
	line := "85" + "231380104" + "00000000100000" + "123456" + strings.Repeat(" ", 24) + strings.Repeat(" ", 25)
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters", len(line))
	}

	rns := NewRoutingNumberSummary()
	rns.Parse(line)

	if rns.CashLetterRoutingNumber != "231380104" {
		t.Fatalf("CashLetterRoutingNumber = %q", rns.CashLetterRoutingNumber)
	}
	if rns.RoutingNumberTotalAmount != 100000 {
		t.Fatalf("RoutingNumberTotalAmount = %d, want 100000", rns.RoutingNumberTotalAmount)
	}
	if rns.RoutingNumberItemCount != 123456 {
		t.Errorf("RoutingNumberItemCount = %d, want 123456", rns.RoutingNumberItemCount)
	}
}

func TestFinding01_RoutingNumberSummaryRoundTrip(t *testing.T) {
	in := NewRoutingNumberSummary()
	in.CashLetterRoutingNumber = "231380104"
	in.RoutingNumberTotalAmount = 987654321
	in.RoutingNumberItemCount = 250000

	out := NewRoutingNumberSummary()
	out.Parse(in.String())

	if out.RoutingNumberItemCount != in.RoutingNumberItemCount {
		t.Errorf("RoutingNumberItemCount after String/Parse = %d, want %d", out.RoutingNumberItemCount, in.RoutingNumberItemCount)
	}
	if out.RoutingNumberTotalAmount != in.RoutingNumberTotalAmount {
		t.Errorf("RoutingNumberTotalAmount after String/Parse = %d, want %d", out.RoutingNumberTotalAmount, in.RoutingNumberTotalAmount)
	}
}
