package ach

import (
	"testing"
)

func finding19Batch(t *testing.T, description string, sequences ...int) Batcher {
	t.Helper()

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = description
	bh.ODFIIdentification = "12104288"
	bh.EffectiveEntryDate = "190817"

	batch := NewBatchPPD(bh)
	for _, seq := range sequences {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 100 * seq
		ed.IndividualName = "Wade Arnold"
		ed.SetTraceNumber(bh.ODFIIdentification, seq)
		batch.AddEntry(ed)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}
	return batch
}

// FlattenBatches returns a new file. The file it was called on is still used
// by the caller and must stay a valid file with the same batches.
func TestFinding19_FlattenBatchesLeavesOriginalFileValid(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile().SetHeader(fh)
	file.AddBatch(finding19Batch(t, "PAYROLL", 1, 2, 3))
	file.AddBatch(finding19Batch(t, "PAYROLL", 4))
	file.AddBatch(finding19Batch(t, "BONUS", 5, 6))
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: file.Validate: %v", err)
	}

	flattened, err := file.FlattenBatches()
	if err != nil {
		t.Fatalf("FlattenBatches: %v", err)
	}
	if len(flattened.Batches) != 2 {
		t.Fatalf("flattened file has %d batches, want 2", len(flattened.Batches))
	}

	if len(file.Batches) != 3 {
		t.Fatalf("original file has %d batches after FlattenBatches, want 3", len(file.Batches))
	}
	wantEntries := []int{3, 1, 2}
	for i, batch := range file.Batches {
		if got := batch.GetHeader().BatchNumber; got != i+1 {
			t.Errorf("original batch %d: header BatchNumber=%d after FlattenBatches, want %d", i, got, i+1)
		}
		if got := batch.GetControl().BatchNumber; got != i+1 {
			t.Errorf("original batch %d: control BatchNumber=%d after FlattenBatches, want %d", i, got, i+1)
		}
		if got := len(batch.GetEntries()); got != wantEntries[i] {
			t.Errorf("original batch %d: %d entries after FlattenBatches, want %d", i, got, wantEntries[i])
		}
	}
	if err := file.Validate(); err != nil {
		t.Errorf("original file is invalid after FlattenBatches: %v", err)
	}
}
