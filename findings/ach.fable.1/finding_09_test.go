package ach

import "testing"

func finding09File(t *testing.T, opts *ValidateOpts, firstSeq int) *File {
	t.Helper()

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "PAYROLL"
	bh.EffectiveEntryDate = "260105"
	bh.ODFIIdentification = "12104288"

	batch := NewBatchPPD(bh)
	for i := 0; i < 4; i++ {
		e := NewEntryDetail()
		e.TransactionCode = CheckingCredit
		e.SetRDFI("231380104")
		e.DFIAccountNumber = "12345678"
		e.Amount = 1000 + firstSeq + i
		e.IndividualName = "Jane Doe"
		e.SetTraceNumber(bh.ODFIIdentification, firstSeq+i)
		batch.AddEntry(e)
	}
	batch.SetValidation(opts)
	if err := batch.Create(); err != nil {
		t.Fatalf("batch create: %v", err)
	}

	// The destination is not a valid routing number, so every file made from
	// this one is only valid with BypassDestinationValidation.
	fh := NewFileHeader()
	fh.ImmediateDestination = "123456789"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile()
	file.SetHeader(fh)
	file.SetValidation(opts)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("input file is invalid: %v", err)
	}
	return file
}

// When a merge has to split its output over several files (line limit), every
// output file must carry the validation options of the input files, not only
// the first one.
func TestFinding09_MergeOverflowFilesKeepValidateOpts(t *testing.T) {
	opts := &ValidateOpts{BypassDestinationValidation: true}

	f1 := finding09File(t, opts, 1)
	f2 := finding09File(t, opts, 11)

	// 8 entries cannot fit into one 8 line file, so there must be several files.
	out, err := MergeFilesWith([]*File{f1, f2}, Conditions{MaxLines: 8})
	if err != nil {
		t.Fatalf("MergeFilesWith: %v", err)
	}
	if len(out) < 2 {
		t.Fatalf("expected the merge to produce several files, got %d", len(out))
	}

	entries := 0
	for i, f := range out {
		for _, b := range f.Batches {
			entries += len(b.GetEntries())
		}
		got := f.GetValidation()
		if got == nil || !got.BypassDestinationValidation {
			t.Errorf("output file %d lost the BypassDestinationValidation option: %+v", i, got)
		}
		if err := f.Validate(); err != nil {
			t.Errorf("output file %d does not validate: %v", i, err)
		}
	}
	if entries != 8 {
		t.Errorf("merged files hold %d entries, want 8", entries)
	}
}
