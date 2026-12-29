package imagecashletter

import (
	"os"
	"testing"
)

// Finding 09: CashLetter.build replaces the CashLetterControl with a new one
// (NewCashLetterControl), which discards the caller's SettlementDate and sets it
// to time.Now(). A settlement date supplied by the user is changed on build.
func TestFinding09CashLetterBuildKeepsSettlementDate(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/icl-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}
	cl := &f.CashLetters[0]
	if cl.CashLetterControl == nil || cl.CashLetterControl.SettlementDate.IsZero() {
		t.Fatal("precondition: fixture cash letter has no SettlementDate")
	}
	want := cl.CashLetterControl.SettlementDate.Format("2006-01-02")

	if err := cl.Create(); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	got := cl.CashLetterControl.SettlementDate.Format("2006-01-02")
	if got != want {
		t.Errorf("SettlementDate after Create() = %s, want %s (user-supplied date was replaced)", got, want)
	}
}
