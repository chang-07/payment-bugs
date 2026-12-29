package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding14_FileHeaderValidateWithHonorsPassedOpts(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank \u2603"

	// Without calling SetValidation, passing AllowSpecialCharacters to ValidateWith must take effect.
	require.NoError(t, fh.ValidateWith(&ValidateOpts{
		AllowSpecialCharacters: true,
	}))

	fh2 := NewFileHeader()
	fh2.ImmediateDestination = "231380104"
	fh2.ImmediateOrigin = "121042882"
	fh2.FileCreationDate = "999999"
	fh2.FileCreationTime = "9999"
	fh2.ImmediateDestinationName = "Dest Bank"
	fh2.ImmediateOriginName = "Origin Bank"

	// Passing SkipFileCreationValidation to ValidateWith must also take effect without SetValidation.
	require.NoError(t, fh2.ValidateWith(&ValidateOpts{
		SkipFileCreationValidation: true,
	}))
}
