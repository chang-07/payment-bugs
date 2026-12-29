package ach

import (
	"fmt"
	"testing"
)

func finding08File(t *testing.T, description string, traceStart int, opts *ValidateOpts) *File {
	t.Helper()

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corp"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = description
	bh.EffectiveEntryDate = "190816"
	bh.ODFIIdentification = "12104288"

	batch, err := NewBatch(bh)
	if err != nil {
		t.Fatal(err)
	}
	batch.SetValidation(opts)
	for i := 0; i < 4; i++ {
		entry := NewEntryDetail()
		entry.TransactionCode = CheckingCredit
		entry.SetRDFI("231380104")
		entry.DFIAccountNumber = "744-5678-99"
		entry.Amount = 100
		entry.IdentificationNumber = "45689033"
		entry.IndividualName = fmt.Sprintf("Receiver %d", traceStart+i)
		entry.SetTraceNumber("12104288", traceStart+i)
		batch.AddEntry(entry)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	file := NewFile()
	file.SetValidation(opts)
	// The destination is not an ABA routing number, which the ValidateOpts allow.
	file.Header.ImmediateDestination = "123456789"
	file.Header.ImmediateOrigin = "121042882"
	file.Header.FileCreationDate = "190816"
	file.Header.ImmediateDestinationName = "Federal Reserve Bank"
	file.Header.ImmediateOriginName = "My Bank Name"
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: input file must be valid with its ValidateOpts: %v", err)
	}
	return file
}

// When merging needs more than one output file, every output file must carry the
// ValidateOpts of the input files, not only the first one.
func TestFinding08_MergeKeepsValidateOptsOnEveryOutputFile(t *testing.T) {
	opts := &ValidateOpts{BypassDestinationValidation: true}

	files := []*File{
		finding08File(t, "PAYROLL1", 1, opts),
		finding08File(t, "PAYROLL2", 11, opts),
		finding08File(t, "PAYROLL3", 21, opts),
	}

	merged, err := MergeFilesWith(files, Conditions{MaxLines: 10})
	if err != nil {
		t.Fatalf("MergeFilesWith: %v", err)
	}
	if len(merged) < 2 {
		t.Fatalf("test setup: expected several output files, got %d", len(merged))
	}
	if merged[0].GetValidation() == nil || !merged[0].GetValidation().BypassDestinationValidation {
		t.Fatal("test setup: the first merged file should carry the ValidateOpts")
	}

	for i := range merged {
		got := merged[i].GetValidation()
		if got == nil || !got.BypassDestinationValidation {
			t.Errorf("merged file %d lost its ValidateOpts: %+v", i, got)
		}
		if err := merged[i].Validate(); err != nil {
			t.Errorf("merged file %d is not valid: %v", i, err)
		}
	}
}
