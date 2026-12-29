package imagecashletter

import (
	"bytes"
	"testing"
)

// finding01File builds a valid file whose first cash letter carries one RoutingNumberSummary.
func finding01File(t *testing.T) *File {
	t.Helper()
	f := NewFile().SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	cl.CashLetterHeader.CollectionTypeIndicator = "01"
	b := NewBundle(mockBundleHeader())
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	b.AddCheckDetail(cd)
	cl.AddBundle(b)
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 5
	cl.AddRoutingNumberSummary(rns)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	f.AddCashLetter(cl)
	if err := f.Create(); err != nil {
		t.Fatalf("File.Create: %v", err)
	}
	return f
}

// A RoutingNumberSummary record present in the file must be stored on the
// parsed CashLetter, not dropped or stored as a nil entry.
func TestFinding01RoutingNumberSummaryIsKeptOnRead(t *testing.T) {
	f := finding01File(t)
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := NewReader(bytes.NewReader(buf.Bytes())).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got.CashLetters) != 1 {
		t.Fatalf("cash letters = %d, want 1", len(got.CashLetters))
	}
	rnss := got.CashLetters[0].RoutingNumberSummary
	if len(rnss) != 1 {
		t.Fatalf("RoutingNumberSummary entries = %d, want 1", len(rnss))
	}
	if rnss[0] == nil {
		t.Fatalf("RoutingNumberSummary[0] is nil: the parsed record was not stored")
	}
	if rnss[0].CashLetterRoutingNumber != "231380104" {
		t.Errorf("CashLetterRoutingNumber = %q, want %q", rnss[0].CashLetterRoutingNumber, "231380104")
	}
	if rnss[0].RoutingNumberTotalAmount != 100000 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 100000", rnss[0].RoutingNumberTotalAmount)
	}
	if rnss[0].RoutingNumberItemCount != 5 {
		t.Errorf("RoutingNumberItemCount = %d, want 5", rnss[0].RoutingNumberItemCount)
	}
}
