package ach

import (
	"testing"
)

// MergeFilesWith splits its result into several files when a condition such
// as MaxLines is reached. Every file of the result has to keep the validation
// options of the merged files, not only the first one.
func TestFinding17_MergeOverflowFilesKeepValidateOpts(t *testing.T) {
	opts := &ValidateOpts{BypassOriginValidation: true}

	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "0000000000" // only accepted with BypassOriginValidation
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "PAYROLL"
	bh.ODFIIdentification = "12104288"
	bh.EffectiveEntryDate = "190817"

	const entries = 20
	batch := NewBatchPPD(bh)
	batch.SetValidation(opts)
	for i := 1; i <= entries; i++ {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 100 * i
		ed.IndividualName = "Wade Arnold"
		ed.SetTraceNumber(bh.ODFIIdentification, i)
		batch.AddEntry(ed)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	file := NewFile().SetHeader(fh)
	file.SetValidation(opts)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: file.Validate: %v", err)
	}

	// Control: without a limit the single merged file keeps the options.
	single, err := MergeFilesWith([]*File{file}, Conditions{})
	if err != nil {
		t.Fatalf("test setup: MergeFilesWith without conditions: %v", err)
	}
	if len(single) != 1 {
		t.Fatalf("test setup: got %d files without conditions", len(single))
	}
	if v := single[0].GetValidation(); v == nil || !v.BypassOriginValidation {
		t.Fatalf("test setup: merged file has validation options %#v", v)
	}
	if err := single[0].Validate(); err != nil {
		t.Fatalf("test setup: merged file is invalid: %v", err)
	}

	merged, err := MergeFilesWith([]*File{file}, Conditions{MaxLines: 10})
	if err != nil {
		t.Fatalf("MergeFilesWith with MaxLines: %v", err)
	}
	if len(merged) < 3 {
		t.Fatalf("got %d merged files, want at least 3", len(merged))
	}

	total := 0
	for i := range merged {
		for _, b := range merged[i].Batches {
			total += len(b.GetEntries())
		}

		v := merged[i].GetValidation()
		if v == nil || !v.BypassOriginValidation {
			t.Errorf("merged file %d lost its validation options: %#v", i, v)
		}
		if err := merged[i].Validate(); err != nil {
			t.Errorf("merged file %d is invalid: %v", i, err)
		}
	}
	if total != entries {
		t.Errorf("merged files hold %d entries, want %d", total, entries)
	}
}
