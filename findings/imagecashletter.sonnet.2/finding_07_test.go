package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FileControl.TotalRecordCount is the number of records of all types in the file, so it must
// include Credit (type 61) records inside a cash letter.
func TestFinding07_FileControlRecordCountIncludesCreditRecords(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	cl.AddCredit(mockCredit())
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	lines := strings.Count(buf.String(), "\n")

	require.Equal(t, lines, file.Control.TotalRecordCount)
}
