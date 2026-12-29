package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// File.Create counts CreditItem (type 62) records but not Credit (type 61) records in
// FileControl.TotalRecordCount, which must include all records of all types.
func TestFinding07_FileControlRecordCountIncludesCreditRecords(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCredit(mockCredit())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	records := strings.Count(buf.String(), "\n")

	require.Equal(t, records, file.Control.TotalRecordCount)
}
