package imagecashletter

import (
	"testing"
	"time"
)

// A SettlementDate set by the caller on the CashLetterControl must survive Create.
func TestFinding06SettlementDateSetByUserIsKept(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	cl.CashLetterControl = NewCashLetterControl()
	want := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	cl.CashLetterControl.SettlementDate = want
	b := NewBundle(mockBundleHeader())
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	b.AddCheckDetail(cd)
	cl.AddBundle(b)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	if got := cl.CashLetterControl.SettlementDate.Format("20060102"); got != want.Format("20060102") {
		t.Errorf("SettlementDate = %s, want %s", got, want.Format("20060102"))
	}
}
