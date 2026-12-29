package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// FileControl.TotalRecordCount is the number of records of all types in the file, so it must
// include RoutingNumberSummary (type 85) records inside a cash letter.
func TestFinding08_FileControlRecordCountIncludesRoutingNumberSummary(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	cl.AddRoutingNumberSummary(mockRoutingNumberSummary())
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	lines := strings.Count(buf.String(), "\n")

	require.Equal(t, lines, file.Control.TotalRecordCount)
}
