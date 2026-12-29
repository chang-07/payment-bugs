package imagecashletter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Reader.parseRoutingNumberSummary parses and validates the record but never stores it, so the
// CashLetter ends up with a nil RoutingNumberSummary entry and the summary data is lost.
func TestFinding04_ReaderKeepsRoutingNumberSummary(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	rns := mockRoutingNumberSummary()
	rns.CashLetterRoutingNumber = "121042882"
	rns.RoutingNumberTotalAmount = 100000
	rns.RoutingNumberItemCount = 1

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	require.Contains(t, buf.String(), "\n85121042882")

	read, err := NewReader(strings.NewReader(buf.String())).Read()
	require.NoError(t, err)
	require.Len(t, read.CashLetters, 1)
	require.Len(t, read.CashLetters[0].RoutingNumberSummary, 1)

	got := read.CashLetters[0].RoutingNumberSummary[0]
	require.NotNil(t, got)
	require.Equal(t, "121042882", got.CashLetterRoutingNumber)
	require.Equal(t, 100000, got.RoutingNumberTotalAmount)
	require.Equal(t, 1, got.RoutingNumberItemCount)
}
