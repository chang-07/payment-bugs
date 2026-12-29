package imagecashletter

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Finding 10: File.Create counts the records that make up TotalRecordCount but
// omits routing number summary records (85). The 99 record therefore reports
// fewer records than the file contains.
func TestFinding10FileControlCountsRoutingNumberSummary(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/icl-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}
	cl := &f.CashLetters[0]
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "121042882"
	rns.RoutingNumberTotalAmount = 5000
	rns.RoutingNumberItemCount = 3
	cl.AddRoutingNumberSummary(rns)

	if err := f.Create(); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	records := len(strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n"))
	if records != f.Control.TotalRecordCount {
		t.Errorf("file contains %d records but FileControl.TotalRecordCount = %d", records, f.Control.TotalRecordCount)
	}
}
