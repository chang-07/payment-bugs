package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Each return in a bundle must receive its own incrementing item sequence number.
func TestFinding02_ReturnItemSequenceNumbersIncrement(t *testing.T) {
	bh := mockBundleHeader()
	bundle := NewBundle(bh)
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = ""
		rd.AddendumCount = 0
		bundle.AddReturnDetail(rd)
	}
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", cl.Bundles[0].Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", cl.Bundles[0].Returns[1].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000003", cl.Bundles[0].Returns[2].EceInstitutionItemSequenceNumber)
}
