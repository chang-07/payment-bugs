package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A RoutingNumberSummary record in a cash letter must be kept when a file is read.
func TestFinding03_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	rns := mockRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	require.Contains(t, buf.String(), "\n85231380104")

	read, err := NewReader(strings.NewReader(buf.String())).Read()
	require.NoError(t, err)
	require.Len(t, read.CashLetters, 1)
	require.Len(t, read.CashLetters[0].RoutingNumberSummary, 1)
	got := read.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, got)
	require.Equal(t, "231380104", got.CashLetterRoutingNumber)
	require.Equal(t, 100000, got.RoutingNumberTotalAmount)
	require.Equal(t, 1, got.RoutingNumberItemCount)
}
