package ach

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// AllowSpecialCharacters must be honored for the batch control record of an IAT batch
// when reading a file.
func TestFinding14_ReaderIATBatchControlAllowSpecialCharacters(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/iat-debit.ach")
	require.NoError(t, err)

	// the unmodified file is valid
	_, err = NewReader(bytes.NewReader(bs)).Read()
	require.NoError(t, err)

	// Put a Windows-1252 encoded registered sign (0xAE), which is not allowed in alphanumeric
	// fields, into the Company Identification (positions 45-48) of the batch control record.
	lines := bytes.Split(bs, []byte("\n"))
	var replaced bool
	for i, line := range lines {
		if bytes.HasPrefix(line, []byte("8")) {
			copy(line[44:48], []byte{'A', 'B', 'C', 0xAE})
			lines[i] = line
			replaced = true
		}
	}
	require.True(t, replaced)
	content := bytes.Join(lines, []byte("\n"))

	r := NewReader(bytes.NewReader(content))
	r.SetValidation(&ValidateOpts{AllowSpecialCharacters: true})
	file, err := r.Read()
	require.NoError(t, err)
	require.Len(t, file.IATBatches, 1)
	require.Equal(t, "ABC®", file.IATBatches[0].Control.CompanyIdentification)
}
