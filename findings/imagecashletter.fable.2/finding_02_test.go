package imagecashletter

import (
	"testing"
)

// RoutingNumberSummary.Parse reads the Routing Number Item Count from the wrong
// columns. The field is 6 digits in positions 26-31, but Parse skips position 26,
// so the most significant digit of the count is lost.
func TestFinding02_RoutingNumberSummaryParseItemCount(t *testing.T) {
	//       type routing    total amount    count   user field + reserved
	line := "85" + "231380104" + "00000012345678" + "123456" + f02Blanks()
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters, want 80", len(line))
	}

	rns := NewRoutingNumberSummary()
	rns.Parse(line)

	if rns.CashLetterRoutingNumber != "231380104" {
		t.Errorf("CashLetterRoutingNumber = %q, want %q", rns.CashLetterRoutingNumber, "231380104")
	}
	if rns.RoutingNumberTotalAmount != 12345678 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 12345678", rns.RoutingNumberTotalAmount)
	}
	if rns.RoutingNumberItemCount != 123456 {
		t.Errorf("RoutingNumberItemCount = %d, want 123456", rns.RoutingNumberItemCount)
	}
}

// The count must survive String followed by Parse.
func TestFinding02_RoutingNumberSummaryRoundTrip(t *testing.T) {
	in := NewRoutingNumberSummary()
	in.CashLetterRoutingNumber = "231380104"
	in.RoutingNumberTotalAmount = 500000
	in.RoutingNumberItemCount = 250000

	out := NewRoutingNumberSummary()
	out.Parse(in.String())

	if out.RoutingNumberItemCount != in.RoutingNumberItemCount {
		t.Errorf("RoutingNumberItemCount after String+Parse = %d, want %d", out.RoutingNumberItemCount, in.RoutingNumberItemCount)
	}
}

func f02Blanks() string {
	s := ""
	for len(s) < 49 {
		s += " "
	}
	return s
}
