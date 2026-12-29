package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding14_FileCreateCountsCreditRecordsInTotalRecordCount(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	cd := mockCheckDetail()
	cd.AddendumCount = 0
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCredit(mockCredit())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	// 01, 10, 61, 20, 25, 70, 90, 99 => 8 records total.
	require.Equal(t, len(lines), file.Control.TotalRecordCount)
}
