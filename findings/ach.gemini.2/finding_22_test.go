package ach

import (
	"testing"
)

func TestFinding22_MergeFilesOverflowPreservesValidateOpts(t *testing.T) {
	opts := &ValidateOpts{
		SkipAll: true,
	}

	newFileWithEntry := func(seq int) *File {
		fh := NewFileHeader()
		fh.ImmediateDestination = "231380104"
		fh.ImmediateOrigin = "121042882"
		fh.FileCreationDate = "260115"
		fh.FileCreationTime = "1200"
		fh.FileIDModifier = "!" // invalid without SkipAll
		fh.ImmediateDestinationName = "Federal Reserve Bank"
		fh.ImmediateOriginName = "My Bank Name"

		bh := NewBatchHeader()
		bh.ServiceClassCode = CreditsOnly
		bh.CompanyName = "My Company"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = PPD
		bh.CompanyEntryDescription = "PAYROLL"
		bh.EffectiveEntryDate = "260115"
		bh.ODFIIdentification = "12104288"

		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.IndividualName = "Jane Doe"
		ed.SetTraceNumber(bh.ODFIIdentification, seq)

		b := NewBatchPPD(bh)
		b.AddEntry(ed)
		b.SetValidation(opts)
		if err := b.Create(); err != nil {
			t.Fatalf("b.Create() failed: %v", err)
		}

		f := NewFile()
		f.SetHeader(fh)
		f.SetValidation(opts)
		f.AddBatch(b)
		if err := f.Create(); err != nil {
			t.Fatalf("f.Create() failed: %v", err)
		}
		return f
	}

	f1 := newFileWithEntry(1)
	f2 := newFileWithEntry(2)

	// MaxLines = 5 allows 1 file header + 1 batch header + 1 entry + 1 batch control + 1 file control = 5 lines,
	// forcing the second entry to overflow into a second output file.
	merged, err := MergeFilesWith([]*File{f1, f2}, Conditions{MaxLines: 5})
	if err != nil {
		t.Fatalf("MergeFilesWith() should preserve ValidateOpts on overflow file and succeed, got error: %v", err)
	}
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged files after overflow, got %d", len(merged))
	}
	for i, mf := range merged {
		if got := mf.GetValidation(); got == nil || !got.SkipAll {
			t.Errorf("merged[%d] lost ValidateOpts (got %#v)", i, got)
		}
		if err := mf.Validate(); err != nil {
			t.Errorf("merged[%d].Validate() failed: %v", i, err)
		}
	}
}
