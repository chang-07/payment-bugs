package ach

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Reading an IAT return with ValidateOpts.CustomReturnCodes must accept a
// non-standard return code, like the reader does for other returns.
func TestFinding06_IATReturnHonorsCustomReturnCodes(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "iat-addenda99.ach"))
	require.NoError(t, err)
	require.Contains(t, string(bs), "799R01")
	input := strings.Replace(string(bs), "799R01", "799R97", 1)

	r := NewReader(strings.NewReader(input))
	r.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	file, err := r.Read()
	require.NoError(t, err)

	require.Len(t, file.IATBatches, 1)
	entries := file.IATBatches[0].GetEntries()
	require.Len(t, entries, 1)
	require.NotNil(t, entries[0].Addenda99)
	require.Equal(t, "R97", entries[0].Addenda99.ReturnCode)
}
