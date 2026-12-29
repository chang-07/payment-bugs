package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding14_FileCreateCountsCreditRecordsInTotalRecordCount(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddendumCount = 0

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

	writtenRecords := 0
	for _, line := range strings.Split(buf.String(), "\n") {
		if len(line) > 0 {
			writtenRecords++
		}
	}

	// FileHeader(1) + CashLetterHeader(1) + Credit(1) + BundleHeader(1) + CheckDetail(1) + BundleControl(1) + CashLetterControl(1) + FileControl(1) = 8
	require.Equal(t, 8, writtenRecords)
	require.Equal(t, writtenRecords, file.Control.TotalRecordCount)
}
