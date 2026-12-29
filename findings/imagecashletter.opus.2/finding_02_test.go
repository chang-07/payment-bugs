package imagecashletter

import (
	"strings"
	"testing"
)

// Finding 02: Reader.parseRoutingNumberSummary parses the type 85 record into a
// local variable and never stores it, so the record appended to the cash
// letter is nil/empty and the routing number summary data is lost.
func TestFinding02ReaderKeepsRoutingNumberSummary(t *testing.T) {
	line := "8523138010400000000123456000007" + strings.Repeat(" ", 49)
	r := NewReader(strings.NewReader(line))
	r.line = line
	r.addCurrentCashLetter(NewCashLetter(mockCashLetterHeader()))

	if err := r.parseLine(); err != nil {
		t.Fatalf("parseLine: %v", err)
	}
	summaries := r.currentCashLetter.GetRoutingNumberSummary()
	if len(summaries) != 1 {
		t.Fatalf("expected 1 routing number summary, got %d", len(summaries))
	}
	rns := summaries[0]
	if rns == nil {
		t.Fatal("routing number summary is nil")
	}
	if rns.CashLetterRoutingNumber != "231380104" {
		t.Errorf("CashLetterRoutingNumber = %q, want 231380104", rns.CashLetterRoutingNumber)
	}
	if rns.RoutingNumberTotalAmount != 123456 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 123456", rns.RoutingNumberTotalAmount)
	}
	if rns.RoutingNumberItemCount != 7 {
		t.Errorf("RoutingNumberItemCount = %d, want 7", rns.RoutingNumberItemCount)
	}
}
