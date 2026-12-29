package imagecashletter

import (
	"testing"
)

// Finding 01: CashLetter.build assigns ECE institution item sequence numbers to
// return items but never advances the counter, so every return in a bundle
// gets sequence number 1 (and so do its addenda A / D). Check items in the same
// situation are numbered 1, 2, 3...
func TestFinding01ReturnSequenceNumbersIncrement(t *testing.T) {
	clh := mockCashLetterHeader()
	clh.CollectionTypeIndicator = "03"
	clh.ReturnsIndicator = "R"
	cl := NewCashLetter(clh)

	bh := mockBundleHeader()
	bh.CollectionTypeIndicator = "03"
	b := NewBundle(bh)
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = ""
		rd.AddendumCount = 0
		b.AddReturnDetail(rd)
	}
	cl.AddBundle(b)

	if err := cl.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}

	want := []string{"000000000000001", "000000000000002", "000000000000003"}
	for i, rd := range b.Returns {
		if rd.EceInstitutionItemSequenceNumber != want[i] {
			t.Errorf("return %d: EceInstitutionItemSequenceNumber = %q, want %q", i, rd.EceInstitutionItemSequenceNumber, want[i])
		}
	}
}
