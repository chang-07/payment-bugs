package ach

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// AllowSpecialCharacters must be honored for the ACHOperatorData of an ADV batch control
// record when reading a file.
func TestFinding13_ReaderADVBatchControlAllowSpecialCharacters(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/adv.ach")
	require.NoError(t, err)

	lines := strings.Split(string(bs), "\n")
	var replaced bool
	for i, line := range lines {
		if strings.HasPrefix(line, "8") {
			lines[i] = strings.Replace(line, "Company Name, Inc", "Company Name® Inc", 1)
			replaced = true
		}
	}
	require.True(t, replaced)

	r := NewReader(strings.NewReader(strings.Join(lines, "\n")))
	r.SetValidation(&ValidateOpts{AllowSpecialCharacters: true})
	file, err := r.Read()
	require.NoError(t, err)
	require.Len(t, file.Batches, 1)
	require.Equal(t, "Company Name® Inc", file.Batches[0].GetADVControl().ACHOperatorData)
}
