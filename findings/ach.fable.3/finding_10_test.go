package ach

import (
	"testing"
)

func finding10FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

// FileHeader.ValidateWith must use the options it is given.
func TestFinding10_FileHeaderValidateWithAllowSpecialCharacters(t *testing.T) {
	opts := &ValidateOpts{AllowSpecialCharacters: true}

	// Control: the same options work when they are stored with SetValidation.
	control := finding10FileHeader()
	control.ImmediateOriginName = "My Bank Name ®"
	control.SetValidation(opts)
	if err := control.Validate(); err != nil {
		t.Fatalf("test setup: header is not accepted with AllowSpecialCharacters: %v", err)
	}

	fh := finding10FileHeader()
	fh.ImmediateOriginName = "My Bank Name ®"
	if err := fh.ValidateWith(&ValidateOpts{}); err == nil {
		t.Fatal("test setup: special character should be rejected without the option")
	}
	if err := fh.ValidateWith(opts); err != nil {
		t.Errorf("FileHeader.ValidateWith ignored AllowSpecialCharacters: %v", err)
	}
}

func TestFinding10_FileHeaderValidateWithSkipFileCreationValidation(t *testing.T) {
	opts := &ValidateOpts{SkipFileCreationValidation: true}

	control := finding10FileHeader()
	control.FileCreationDate = "2019-08-16X"
	control.SetValidation(opts)
	if err := control.Validate(); err != nil {
		t.Fatalf("test setup: header is not accepted with SkipFileCreationValidation: %v", err)
	}

	fh := finding10FileHeader()
	fh.FileCreationDate = "2019-08-16X"
	if err := fh.ValidateWith(&ValidateOpts{}); err == nil {
		t.Fatal("test setup: bad creation date should be rejected without the option")
	}
	if err := fh.ValidateWith(opts); err != nil {
		t.Errorf("FileHeader.ValidateWith ignored SkipFileCreationValidation: %v", err)
	}
}

// The same options given to File.ValidateWith must reach the file header.
func TestFinding10_FileValidateWithAllowSpecialCharacters(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "PAYROLL"
	bh.ODFIIdentification = "12104288"
	bh.EffectiveEntryDate = "190816"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 100
	ed.IndividualName = "Wade Arnold"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	file := NewFile().SetHeader(finding10FileHeader())
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}
	file.Header.ImmediateOriginName = "My Bank Name ®"

	if err := file.ValidateWith(&ValidateOpts{}); err == nil {
		t.Fatal("test setup: special character should be rejected without the option")
	}
	if err := file.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
		t.Errorf("File.ValidateWith ignored AllowSpecialCharacters for the file header: %v", err)
	}
}
