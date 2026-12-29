package ach

import (
	"fmt"
	"os"
	"testing"
)

// An ADV file's entry hash is the sum of its batches' entry hashes and, like every other
// file-level entry hash, must be limited to 10 digits. createFileADV stores the raw sum,
// so Create() produces a file control that fails its own totals validation.
func TestFinding06ADVFileEntryHashIsTruncatedTo10Digits(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/adv-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}

	// Each batch hash is 90 * 99999999 = 8999999910, which is below 10 digits, but two
	// batches together sum to more than 10 digits.
	f.Batches[0].GetHeader().OriginatorStatusCode = 0
	base := *f.Batches[0].GetADVEntries()[0]
	f.Batches[0].DeleteADVEntries(func(*ADVEntryDetail) bool { return true })

	rdfi := "99999999"
	checkDigit := fmt.Sprintf("%d", CalculateCheckDigit(rdfi))
	for k := 0; k < 2; k++ {
		var b Batcher
		if k == 0 {
			b = f.Batches[0]
		} else {
			nh := *f.Batches[0].GetHeader()
			nb, err := NewBatch(&nh)
			if err != nil {
				t.Fatal(err)
			}
			b = nb
		}
		for i := 0; i < 90; i++ {
			e := base
			e.RDFIIdentification = rdfi
			e.CheckDigit = checkDigit
			b.AddADVEntry(&e)
		}
		if err := b.Create(); err != nil {
			t.Fatalf("batch %d create: %v", k, err)
		}
		if k == 1 {
			f.AddBatch(b)
		}
	}

	if err := f.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	if err := f.ValidateTotals(); err != nil {
		t.Fatalf("ValidateTotals after Create: %v (file control EntryHash = %d)", err, f.ADVControl.EntryHash)
	}
	if f.ADVControl.EntryHash != 7999999820 {
		t.Fatalf("ADV file control EntryHash = %d, want 7999999820 (10 digits)", f.ADVControl.EntryHash)
	}
}
