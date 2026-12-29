package ach

import "testing"

func finding08File(t *testing.T, entries int, opts *ValidateOpts) *File {
	t.Helper()

	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Name"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = PPD
	bh.CompanyEntryDescription = "PAYMENT"
	bh.EffectiveEntryDate = "300102"
	bh.ODFIIdentification = "12104288"

	batch := NewBatchPPD(bh)
	for i := 1; i <= entries; i++ {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingDebit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "12345678"
		ed.Amount = 1000 * i
		ed.IndividualName = "Jane Doe"
		ed.SetTraceNumber(bh.ODFIIdentification, i)
		batch.AddEntry(ed)
	}
	if err := batch.Create(); err != nil {
		t.Fatal(err)
	}

	fh := NewFileHeader()
	fh.ImmediateOrigin = "121042882"
	fh.ImmediateDestination = "231380104"
	fh.FileCreationDate = "300101"
	fh.FileCreationTime = "1200"
	file := NewFile().SetHeader(fh)
	if opts != nil {
		file.SetValidation(opts)
	}
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}
	return file
}

// When a merge has to split its output into several files, every output file must carry the
// ValidateOpts of the merged input files (not only the first one).
func TestFinding08_MergeKeepsValidateOptsOnOverflowFiles(t *testing.T) {
	opts := &ValidateOpts{AllowSpecialCharacters: true}
	in := finding08File(t, 6, opts)

	// 2 (file header/control) + 2 (batch header/control) + 3 entries per file
	out, err := MergeFilesWith([]*File{in}, Conditions{MaxLines: 7})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 2 {
		t.Fatalf("expected the merge to overflow into several files, got %d", len(out))
	}
	for i := range out {
		got := out[i].GetValidation()
		if got == nil || !got.AllowSpecialCharacters {
			t.Errorf("merged file[%d] lost the ValidateOpts of its inputs: %#v", i, got)
		}
	}
}
