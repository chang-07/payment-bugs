package ach

import "testing"

func finding07Header() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateOrigin = "121042882"
	fh.ImmediateDestination = "231380104"
	fh.FileCreationDate = "300101"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

// FileHeader.ValidateWith(opts) must honor the opts it is given, not just the opts
// previously stored on the header with SetValidation.
func TestFinding07_FileHeaderValidateWithAllowSpecialCharacters(t *testing.T) {
	fh := finding07Header()
	fh.ImmediateOriginName = "My ★ Bank"

	if err := fh.ValidateWith(nil); err == nil {
		t.Fatal("expected special characters to be rejected by default")
	}
	if err := fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
		t.Errorf("AllowSpecialCharacters passed to ValidateWith was ignored: %v", err)
	}
}

func TestFinding07_FileHeaderValidateWithSkipFileCreationValidation(t *testing.T) {
	fh := finding07Header()
	fh.FileCreationDate = "not-a-date!"

	if err := fh.ValidateWith(nil); err == nil {
		t.Fatal("expected invalid FileCreationDate to be rejected by default")
	}
	if err := fh.ValidateWith(&ValidateOpts{SkipFileCreationValidation: true}); err != nil {
		t.Errorf("SkipFileCreationValidation passed to ValidateWith was ignored: %v", err)
	}
}
