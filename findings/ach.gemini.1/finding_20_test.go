package ach

import (
	"testing"
)

func TestFinding20_FlattenBatchesDoesNotMutateOriginalFile(t *testing.T) {
	orig := NewFile()
	orig.SetHeader(mockFileHeader())

	bh1 := mockBatchPPDHeader()
	b1 := NewBatchPPD(bh1)
	e1 := mockPPDEntryDetail()
	e1.SetTraceNumber(bh1.ODFIIdentification, 1)
	b1.AddEntry(e1)
	if err := b1.Create(); err != nil {
		t.Fatalf("b1.Create() failed: %v", err)
	}

	bh2 := mockBatchPPDHeader()
	b2 := NewBatchPPD(bh2)
	e2 := mockPPDEntryDetail()
	e2.SetTraceNumber(bh2.ODFIIdentification, 2)
	b2.AddEntry(e2)
	if err := b2.Create(); err != nil {
		t.Fatalf("b2.Create() failed: %v", err)
	}

	// Third batch has a distinct CompanyName so it cannot merge with b1+b2.
	// In orig it is BatchNumber 3; in the flattened file it becomes BatchNumber 2.
	bh3 := mockBatchPPDHeader()
	bh3.CompanyName = "Other Company"
	b3 := NewBatchPPD(bh3)
	e3 := mockPPDEntryDetail()
	e3.SetTraceNumber(bh3.ODFIIdentification, 3)
	b3.AddEntry(e3)
	if err := b3.Create(); err != nil {
		t.Fatalf("b3.Create() failed: %v", err)
	}

	orig.AddBatch(b1)
	orig.AddBatch(b2)
	orig.AddBatch(b3)
	if err := orig.Create(); err != nil {
		t.Fatalf("orig.Create() failed: %v", err)
	}
	if err := orig.Validate(); err != nil {
		t.Fatalf("orig.Validate() failed before FlattenBatches: %v", err)
	}

	flattened, err := orig.FlattenBatches()
	if err != nil {
		t.Fatalf("orig.FlattenBatches() failed: %v", err)
	}
	if len(flattened.Batches) != 2 {
		t.Fatalf("expected 2 flattened batches, got %d", len(flattened.Batches))
	}

	if got := orig.Batches[2].GetHeader().BatchNumber; got != 3 {
		t.Errorf("original batch 2 header BatchNumber mutated to %d, want 3", got)
	}
	if err := orig.Validate(); err != nil {
		t.Errorf("original file became invalid after FlattenBatches(): %v", err)
	}
}
