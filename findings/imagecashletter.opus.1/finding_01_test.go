package imagecashletter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Reader.parseRoutingNumberSummary parses the type 85 record but never stores it,
// so the RoutingNumberSummary attached to the cash letter is empty.
func TestFinding01_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	f := NewFile()
	f.SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1
	rns.UserField = "SUMMARY"
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))
	require.Contains(t, buf.String(), "\n85231380104")

	read, err := NewReader(&buf).Read()
	require.NoError(t, err)
	require.Len(t, read.CashLetters, 1)
	summaries := read.CashLetters[0].GetRoutingNumberSummary()
	require.Len(t, summaries, 1)
	require.NotNil(t, summaries[0])
	require.Equal(t, "231380104", summaries[0].CashLetterRoutingNumber)
	require.Equal(t, 100000, summaries[0].RoutingNumberTotalAmount)
	require.Equal(t, 1, summaries[0].RoutingNumberItemCount)
	require.Equal(t, "SUMMARY", summaries[0].UserField)
}
