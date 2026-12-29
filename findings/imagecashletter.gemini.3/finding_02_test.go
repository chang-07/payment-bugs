package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding02_ReaderPreservesRoutingNumberSummary(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	cd := mockCheckDetail()
	cd.AddendumCount = 0

	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1
	rns.UserField = "RNS DATA"

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	readFile, err := NewReader(&buf).Read()
	require.NoError(t, err)
	require.Len(t, readFile.CashLetters, 1)
	require.Len(t, readFile.CashLetters[0].RoutingNumberSummary, 1)

	got := readFile.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, got)
	require.Equal(t, "231380104", got.CashLetterRoutingNumber)
	require.Equal(t, 100000, got.RoutingNumberTotalAmount)
	require.Equal(t, 1, got.RoutingNumberItemCount)
	require.Equal(t, "RNS DATA", got.UserField)
}
