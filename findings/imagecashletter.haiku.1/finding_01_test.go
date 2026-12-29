package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 01: Reader.parseRoutingNumberSummary parses the routing number summary (85)
// record but never stores it, so the cash letter gets a nil entry instead.
func TestFinding01_RoutingNumberSummaryIsStoredOnRead(t *testing.T) {
	f := NewFile()
	f.SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	cl.AddRoutingNumberSummary(mockRoutingNumberSummary())
	require.NoError(t, cl.Create())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))

	file, err := NewReader(bytes.NewReader(buf.Bytes())).Read()
	require.NoError(t, err)
	require.Len(t, file.CashLetters, 1)

	rns := file.CashLetters[0].GetRoutingNumberSummary()
	require.Len(t, rns, 1)
	require.NotNil(t, rns[0])
	require.Equal(t, "231380104", rns[0].CashLetterRoutingNumber)
	require.Equal(t, 100000, rns[0].RoutingNumberTotalAmount)
	require.Equal(t, 1, rns[0].RoutingNumberItemCount)
}
