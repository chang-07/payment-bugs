package imagecashletter

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 04: CashLetter.build declares rdSequenceNumber once, outside the return loop,
// and never increments it, so every return gets the same ECE item sequence number.
func TestFinding04_ReturnSequenceNumbersAreIncrementing(t *testing.T) {
	b := NewBundle(mockBundleHeader())
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.EceInstitutionItemSequenceNumber = ""
		b.AddReturnDetail(rd)
	}
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	returns := cl.Bundles[0].GetReturns()
	require.Len(t, returns, 3)
	for i, rd := range returns {
		seq, err := strconv.Atoi(rd.EceInstitutionItemSequenceNumber)
		require.NoError(t, err)
		require.Equal(t, i+1, seq, "return %d sequence number", i+1)
	}
}
