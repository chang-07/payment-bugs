package ach

import (
	"path/filepath"
	"testing"
)

// ValidateWith(opts) must validate with the options passed by the caller.
func TestFinding12_FileHeaderValidateWithUsesGivenOpts(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Fédéral ® Bank"
	fh.ImmediateOriginName = "My Bank Name"

	// Without options the special characters are rejected.
	if err := fh.ValidateWith(nil); err == nil {
		t.Fatal("test setup: expected special characters to be rejected by default")
	}
	if err := fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
		t.Errorf("FileHeader.ValidateWith ignored AllowSpecialCharacters: %v", err)
	}
}

func TestFinding12_FileValidateWithAllowSpecialCharacters(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "ppd-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	file.Header.ImmediateOriginName = "My Bänk ® Name"

	if err := file.ValidateWith(nil); err == nil {
		t.Fatal("test setup: expected special characters to be rejected by default")
	}
	if err := file.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
		t.Errorf("File.ValidateWith ignored AllowSpecialCharacters: %v", err)
	}
}
