package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Reader.parseRoutingNumberSummary parses the type 85 record into a local
// variable and never stores it, so the record appended to the cash letter is
// nil (or a stale value) instead of the record that was read.
func TestFinding01_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	f := NewFile()
	f.SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	b.AddCheckDetail(cd)
	cl.AddBundle(b)

	rns := NewRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "231380104"
	rns.RoutingNumberTotalAmount = 777
	rns.RoutingNumberItemCount = 3
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	f.AddCashLetter(cl)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))

	out, err := NewReader(strings.NewReader(buf.String())).Read()
	require.NoError(t, err)
	require.Len(t, out.CashLetters, 1)
	summaries := out.CashLetters[0].GetRoutingNumberSummary()
	require.Len(t, summaries, 1)
	require.NotNil(t, summaries[0])
	require.Equal(t, "231380104", summaries[0].CashLetterRoutingNumber)
	require.Equal(t, 777, summaries[0].RoutingNumberTotalAmount)
	require.Equal(t, 3, summaries[0].RoutingNumberItemCount)
}

func TestFinding01_ParseRoutingNumberSummaryStoresRecord(t *testing.T) {
	line := "8523138010400000000005555000007                                                 "
	r := NewReader(strings.NewReader(line))
	r.line = line
	r.addCurrentCashLetter(NewCashLetter(mockCashLetterHeader()))

	require.NoError(t, r.parseLine())
	summaries := r.currentCashLetter.GetRoutingNumberSummary()
	require.Len(t, summaries, 1)
	require.NotNil(t, summaries[0])
	require.Equal(t, 5555, summaries[0].RoutingNumberTotalAmount)
	require.Equal(t, 7, summaries[0].RoutingNumberItemCount)
}
