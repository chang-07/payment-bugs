package ach

import (
	"testing"
)

func TestFinding17_FileHeaderValidateWithHonorsPassedValidateOpts(t *testing.T) {
	t.Run("AllowSpecialCharacters passed to ValidateWith", func(t *testing.T) {
		fh := mockFileHeader()
		fh.ImmediateOriginName = "Łomża Bank"

		if err := fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}); err != nil {
			t.Errorf("FileHeader.ValidateWith(AllowSpecialCharacters=true) returned error: %v", err)
		}
	})

	t.Run("SkipFileCreationValidation passed to ValidateWith", func(t *testing.T) {
		fh := mockFileHeader()
		fh.FileCreationDate = "INVALID"

		if err := fh.ValidateWith(&ValidateOpts{SkipFileCreationValidation: true}); err != nil {
			t.Errorf("FileHeader.ValidateWith(SkipFileCreationValidation=true) returned error: %v", err)
		}
	})
}
