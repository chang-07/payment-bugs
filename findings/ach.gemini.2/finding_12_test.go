package ach

import (
	"testing"
)

func TestFinding12_FileHeaderValidateWithRespectsPassedOpts(t *testing.T) {
	newFH := func() FileHeader {
		fh := NewFileHeader()
		fh.ImmediateDestination = "231380104"
		fh.ImmediateOrigin = "121042882"
		fh.FileCreationDate = "260115"
		fh.FileCreationTime = "1200"
		fh.ImmediateDestinationName = "Federal Reserve Bank"
		fh.ImmediateOriginName = "My Bank Name"
		return fh
	}

	t.Run("AllowSpecialCharacters", func(t *testing.T) {
		fh := newFH()
		fh.ImmediateOriginName = "Łomża Bank"

		if err := fh.Validate(); err == nil {
			t.Fatalf("expected Validate() to reject special characters by default")
		}
		if err := fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
			t.Errorf("ValidateWith(AllowSpecialCharacters: true) should pass, got: %v", err)
		}
	})

	t.Run("SkipFileCreationValidation", func(t *testing.T) {
		fh := newFH()
		fh.FileCreationDate = "INVALID"

		if err := fh.Validate(); err == nil {
			t.Fatalf("expected Validate() to reject invalid FileCreationDate by default")
		}
		if err := fh.ValidateWith(&ValidateOpts{SkipFileCreationValidation: true}); err != nil {
			t.Errorf("ValidateWith(SkipFileCreationValidation: true) should pass, got: %v", err)
		}
	})
}
