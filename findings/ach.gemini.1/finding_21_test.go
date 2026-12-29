package ach

import (
	"testing"
)

func TestFinding21_MergeFilesWithPreservesValidateOptsOnOverflowFiles(t *testing.T) {
	opts := &ValidateOpts{
		BypassDestinationValidation: true,
	}

	makeFile := func(traceNum string) *File {
		f := NewFile()
		f.SetValidation(opts)
		fh := mockFileHeader()
		fh.ImmediateDestination = "123456789" // fails ABA check unless BypassDestinationValidation is set
		fh.SetValidation(opts)
		f.SetHeader(fh)

		b := NewBatchPPD(mockBatchPPDHeader())
		e := mockPPDEntryDetail()
		e.TraceNumber = traceNum
		b.AddEntry(e)
		if err := b.Create(); err != nil {
			t.Fatalf("batch.Create() failed: %v", err)
		}
		f.AddBatch(b)
		if err := f.Create(); err != nil {
			t.Fatalf("file.Create() failed: %v", err)
		}
		if err := f.Validate(); err != nil {
			t.Fatalf("input file.Validate() failed: %v", err)
		}
		return f
	}

	f1 := makeFile("231380100000001")
	f2 := makeFile("231380100000002")

	// MaxLines: 6 forces each entry into its own output file (Header+BatchHeader+Entry+BatchControl+FileControl = 5 lines).
	merged, err := MergeFilesWith([]*File{f1, f2}, Conditions{MaxLines: 6})
	if err != nil {
		t.Fatalf("MergeFilesWith() failed: %v", err)
	}
	if len(merged) < 2 {
		t.Fatalf("expected at least 2 merged overflow files, got %d", len(merged))
	}

	for i, mf := range merged {
		if err := mf.Validate(); err != nil {
			t.Errorf("merged file %d failed Validate() (lost ValidateOpts on overflow): %v", i, err)
		}
	}
}
