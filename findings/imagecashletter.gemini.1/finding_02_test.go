package imagecashletter

import (
	"bytes"
	"strings"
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
	rns.UserField = "RNS1"

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	parsed, err := NewReader(strings.NewReader(buf.String())).Read()
	require.NoError(t, err)
	require.Len(t, parsed.CashLetters, 1)
	require.Len(t, parsed.CashLetters[0].RoutingNumberSummary, 1)

	got := parsed.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, got)
	require.Equal(t, rns.CashLetterRoutingNumber, got.CashLetterRoutingNumber)
	require.Equal(t, rns.RoutingNumberTotalAmount, got.RoutingNumberTotalAmount)
	require.Equal(t, rns.RoutingNumberItemCount, got.RoutingNumberItemCount)
	require.Equal(t, rns.UserField, got.UserField)
}
