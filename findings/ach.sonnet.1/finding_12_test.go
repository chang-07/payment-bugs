package ach

import "testing"

// The ADV file control Entry Hash is a 10 digit field holding the least significant ten digits of
// the sum of the batch entry hashes. File.Create must truncate it, as it does for non-ADV files.
func TestFinding12_ADVFileControlEntryHashTruncatedToTenDigits(t *testing.T) {
	b1 := mockBatchADV(t)
	b2 := mockBatchADV(t)
	// Batch hashes are each valid 10 digit values. Their sum has 11 digits.
	b1.GetADVControl().EntryHash = 9999999999
	b2.GetADVControl().EntryHash = 5

	file := NewFile().SetHeader(mockFileHeader())
	file.AddBatch(b1)
	file.AddBatch(b2)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}

	want := 4 // (9999999999 + 5) % 10^10
	if got := file.ADVControl.EntryHash; got != want {
		t.Errorf("ADVControl.EntryHash=%d, want %d", got, want)
	}
	if n := len(file.ADVControl.String()); n != 94 {
		t.Errorf("ADV file control record is %d characters, want 94", n)
	}
}
