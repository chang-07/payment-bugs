package ach

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateOpts.CustomReturnCodes must be honored for IAT return entries
// read by the Reader, as it is for domestic return entries.
func TestFinding10_ReaderIATAddenda99CustomReturnCodes(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "iat-addenda99.ach"))
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(string(bs), "799R01"))
	bs = []byte(strings.Replace(string(bs), "799R01", "799R97", 1))

	// Without the option R97 is rejected
	_, err = NewReader(bytes.NewReader(bs)).Read()
	require.Error(t, err)

	r := NewReader(bytes.NewReader(bs))
	r.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	file, err := r.Read()
	require.NoError(t, err)
	require.Len(t, file.IATBatches, 1)

	var found bool
	for _, ed := range file.IATBatches[0].Entries {
		if ed.Addenda99 != nil {
			found = true
			require.Equal(t, "R97", ed.Addenda99.ReturnCode)
		}
	}
	require.True(t, found)
}
