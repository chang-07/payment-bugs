package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// File.Validate must validate IAT batches the same way it validates domestic batches,
// otherwise a file with an invalid IAT batch header can be validated and written.
func TestFinding10_FileValidateChecksIATBatches(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddIATBatch(mockIATBatch(t))
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	file.IATBatches[0].Header.ISODestinationCountryCode = "ZZ" // not an ISO 3166 country
	require.Error(t, file.IATBatches[0].Validate())
	require.Error(t, file.Validate())

	var sb strings.Builder
	require.Error(t, NewWriter(&sb).Write(file))
}
