package imagecashletter

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Finding 02: Reader.parseRoutingNumberSummary parses the 85 record into a local
// variable and discards it. parseLine then appends the (never assigned) current
// RoutingNumberSummary, which is nil, so the cash letter holds a nil summary and
// the record content is lost.
func TestFinding02RoutingNumberSummaryReadIsKept(t *testing.T) {
	lines := finding02WrittenLines(t)

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "121042882"
	rns.RoutingNumberTotalAmount = 5000
	rns.RoutingNumberItemCount = 3
	rnsLine := rns.String()

	var withRNS []string
	inserted := false
	for _, l := range lines {
		if !inserted && strings.HasPrefix(l, "90") {
			withRNS = append(withRNS, rnsLine)
			inserted = true
		}
		withRNS = append(withRNS, l)
	}
	if !inserted {
		t.Fatal("precondition: no cash letter control (90) record found")
	}

	f, err := NewReader(strings.NewReader(strings.Join(withRNS, "\n") + "\n")).Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if len(f.CashLetters) == 0 {
		t.Fatal("no cash letters read")
	}
	// The 85 record was inserted before the first cash letter's 90 record.
	got := f.CashLetters[0].RoutingNumberSummary
	if len(got) != 1 {
		t.Fatalf("routing number summaries = %d, want 1", len(got))
	}
	if got[0] == nil {
		t.Fatal("routing number summary read from the file is nil; record content was discarded")
	}
	if got[0].CashLetterRoutingNumber != "121042882" {
		t.Errorf("CashLetterRoutingNumber = %q, want 121042882", got[0].CashLetterRoutingNumber)
	}
	if got[0].RoutingNumberTotalAmount != 5000 {
		t.Errorf("RoutingNumberTotalAmount = %d, want 5000", got[0].RoutingNumberTotalAmount)
	}
}

func finding02WrittenLines(t *testing.T) []string {
	t.Helper()
	bs, err := os.ReadFile("test/testdata/icl-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
}
