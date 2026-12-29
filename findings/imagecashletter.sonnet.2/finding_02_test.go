package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Return items in a bundle must receive incrementing ECE institution item sequence numbers
// (as check items do) so each item in the bundle is uniquely identified.
func TestFinding02_ReturnItemSequenceNumbersIncrement(t *testing.T) {
	b := NewBundle(mockBundleHeader())
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = ""
		rd.AddendumCount = 0
		b.AddReturnDetail(rd)
	}

	cl := NewCashLetter(mockCashLetterHeader())
	cl.GetHeader().CollectionTypeIndicator = "03"
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", cl.Bundles[0].Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", cl.Bundles[0].Returns[1].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000003", cl.Bundles[0].Returns[2].EceInstitutionItemSequenceNumber)
}
