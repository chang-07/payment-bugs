package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CashLetter.build assigns ECE Institution Item Sequence Numbers to returns but never
// increments the counter, so every return in a bundle gets the same sequence number
// (and the same BOFD / endorsing bank item sequence numbers in its addenda).
func TestFinding03_ReturnSequenceNumbersIncrement(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = ""
		rd.AddendumCount = 2
		rd.AddReturnDetailAddendumA(mockReturnDetailAddendumA())
		rd.AddReturnDetailAddendumD(mockReturnDetailAddendumD())
		b.AddReturnDetail(rd)
	}
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", b.Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", b.Returns[1].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000003", b.Returns[2].EceInstitutionItemSequenceNumber)

	require.Equal(t, "000000000000002", b.Returns[1].ReturnDetailAddendumA[0].BOFDItemSequenceNumber)
	require.Equal(t, "000000000000003", b.Returns[2].ReturnDetailAddendumD[0].EndorsingBankItemSequenceNumber)
}
