package ach

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// CustomReturnCodes must be honored for the Addenda99 records of IAT return entries
// the same way as it is for domestic return entries.
func TestFinding05_IATAddenda99HonorsCustomReturnCodes(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/iat-addenda99.ach")
	require.NoError(t, err)
	content := strings.Replace(string(bs), "799R01", "799R97", 1)
	require.Contains(t, content, "799R97")

	r := NewReader(strings.NewReader(content))
	r.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	file, err := r.Read()
	require.NoError(t, err)
	require.Len(t, file.IATBatches, 1)
	require.Equal(t, "R97", file.IATBatches[0].Entries[0].Addenda99.ReturnCode)
}
