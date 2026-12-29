package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding05_CashLetterBuildIncrementsReturnSequenceNumbers(t *testing.T) {
	rd1 := mockReturnDetail()
	rd1.EceInstitutionItemSequenceNumber = ""
	rd1.AddendumCount = 0

	rd2 := mockReturnDetail()
	rd2.EceInstitutionItemSequenceNumber = ""
	rd2.AddendumCount = 0

	returnBundle := NewBundle(mockBundleHeader())
	returnBundle.AddReturnDetail(rd1)
	returnBundle.AddReturnDetail(rd2)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(returnBundle)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", cl.Bundles[0].Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", cl.Bundles[0].Returns[1].EceInstitutionItemSequenceNumber)
}
