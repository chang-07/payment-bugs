package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// A RoutingNumberSummary record in a file must be present, with its values, after reading the file.
func TestFinding04_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddendumCount = 1
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.GetHeader().CollectionTypeIndicator = "01"
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(mockRoutingNumberSummary())

	require.NoError(t, cl.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))

	read, err := NewReader(&buf).Read()
	require.NoError(t, err)
	require.Len(t, read.CashLetters, 1)
	require.Len(t, read.CashLetters[0].RoutingNumberSummary, 1)
	rns := read.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, rns)
	require.Equal(t, "231380104", rns.CashLetterRoutingNumber)
	require.Equal(t, 100000, rns.RoutingNumberTotalAmount)
	require.Equal(t, 1, rns.RoutingNumberItemCount)
}
