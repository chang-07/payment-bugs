package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// FileHeader.ValidateWith must apply the flags in the ValidateOpts it is given.
func TestFinding13_FileHeaderValidateWithAllowSpecialCharacters(t *testing.T) {
	fh := mockFileHeader()
	fh.ImmediateOriginName = "My Bank ☃"

	require.Error(t, fh.ValidateWith(nil))
	require.NoError(t, fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}))
}

func TestFinding13_FileHeaderValidateWithSkipFileCreationValidation(t *testing.T) {
	fh := mockFileHeader()
	fh.FileCreationDate = "2019-13-45"

	require.Error(t, fh.ValidateWith(nil))
	require.NoError(t, fh.ValidateWith(&ValidateOpts{SkipFileCreationValidation: true}))
}
