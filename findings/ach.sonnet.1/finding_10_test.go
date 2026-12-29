package ach

import "testing"

func finding10File(t *testing.T, effectiveDate string, seq int) *File {
	t.Helper()

	iat := mockIATBatch(t)
	iat.Header.EffectiveEntryDate = effectiveDate
	iat.Entries[0].SetTraceNumber(iat.Header.ODFIIdentification, seq)
	if err := iat.build(); err != nil {
		t.Fatal(err)
	}

	file := NewFile().SetHeader(mockFileHeader())
	file.AddIATBatch(iat)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}
	return file
}

func finding10CountIATBatches(files []*File) (batches int) {
	for _, f := range files {
		batches += len(f.IATBatches)
	}
	return batches
}

// IAT batches with different effective entry dates settle on different days, so merging
// files must keep them in separate batches (as it does for domestic batches).
func TestFinding10_MergeKeepsIATBatchesWithDifferentEffectiveEntryDate(t *testing.T) {
	f1 := finding10File(t, "300102", 1)
	f2 := finding10File(t, "300103", 2)

	out, err := MergeFiles([]*File{f1, f2})
	if err != nil {
		t.Fatal(err)
	}
	if got := finding10CountIATBatches(out); got != 2 {
		t.Errorf("expected 2 IAT batches after merge, got %d (effective entry dates were mixed)", got)
	}
}
