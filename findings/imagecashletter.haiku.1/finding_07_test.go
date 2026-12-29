package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 07: File.Create does not count credit (61) or routing number summary (85) records
// in FileControl.TotalRecordCount, so the control total disagrees with the written file.
func TestFinding07_FileControlCountsEveryWrittenRecord(t *testing.T) {
	f := NewFile()
	f.SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	cl.AddCredit(mockCredit())
	cl.AddCreditItem(mockCreditItem())
	cl.AddRoutingNumberSummary(mockRoutingNumberSummary())
	require.NoError(t, cl.Create())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))
	written := len(strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n"))

	require.Equal(t, written, f.Control.TotalRecordCount)
}
