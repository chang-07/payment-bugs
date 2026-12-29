package ach

import "testing"

// File.ValidateWith and FileHeader.ValidateWith take validation options as an
// argument; those options apply to the file header. AllowSpecialCharacters
// passed this way must be used for the file header name fields.
func TestFinding19_FileHeaderValidateWithUsesGivenOptions(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank ®"

	// control: without the option the special character is rejected
	if err := fh.Validate(); err == nil {
		t.Fatal("expected the special character to be rejected without options")
	}

	// control: the option works when it is stored on the header
	stored := fh
	stored.SetValidation(&ValidateOpts{AllowSpecialCharacters: true})
	if err := stored.Validate(); err != nil {
		t.Fatalf("AllowSpecialCharacters set with SetValidation was not honored: %v", err)
	}

	// the same option given to ValidateWith must work as well
	if err := fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
		t.Errorf("FileHeader.ValidateWith ignored AllowSpecialCharacters: %v", err)
	}
}
