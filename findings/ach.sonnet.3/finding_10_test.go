package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateWith documents that the opts passed in override the ones set on the header.
func TestFinding10_FileHeaderValidateWithOptsAllowSpecialCharacters(t *testing.T) {
	fh := mockFileHeader()
	fh.ImmediateOriginName = "Bank ® Origin"
	require.Error(t, fh.Validate())

	require.NoError(t, fh.ValidateWith(&ValidateOpts{AllowSpecialCharacters: true}))
}

func TestFinding10_FileHeaderValidateWithOptsSkipFileCreationValidation(t *testing.T) {
	fh := mockFileHeader()
	fh.FileCreationDate = "99/99/99"
	require.Error(t, fh.Validate())

	require.NoError(t, fh.ValidateWith(&ValidateOpts{SkipFileCreationValidation: true}))
}
