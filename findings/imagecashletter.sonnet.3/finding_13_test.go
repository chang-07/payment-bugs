package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CashLetter.build keeps a caller supplied EndorsingBankItemSequenceNumber on CheckDetailAddendumC but
// always overwrites it on ReturnDetailAddendumD with the sequence number of the return item.
func TestFinding13_CashLetterCreateKeepsReturnAddendumDItemSequenceNumber(t *testing.T) {
	rd := mockReturnDetail()
	rd.AddReturnDetailAddendumA(mockReturnDetailAddendumA())
	rd.AddReturnDetailAddendumB(mockReturnDetailAddendumB())
	rd.AddReturnDetailAddendumC(mockReturnDetailAddendumC())
	addendumD := mockReturnDetailAddendumD()
	addendumD.EndorsingBankItemSequenceNumber = "000000000000042"
	rd.AddReturnDetailAddendumD(addendumD)

	bundle := NewBundle(mockBundleHeader())
	bundle.AddReturnDetail(rd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000042", cl.Bundles[0].Returns[0].ReturnDetailAddendumD[0].EndorsingBankItemSequenceNumber)
}
