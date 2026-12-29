package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding09_CashLetterBuildIncrementsReturnSequenceNumbers(t *testing.T) {
	bh := mockBundleHeader()
	bh.CollectionTypeIndicator = "03"
	bundle := NewBundle(bh)

	rd1 := mockReturnDetail()
	rd1.AddendumCount = 0
	rd1.EceInstitutionItemSequenceNumber = ""

	rd2 := mockReturnDetail()
	rd2.AddendumCount = 0
	rd2.EceInstitutionItemSequenceNumber = ""

	bundle.AddReturnDetail(rd1)
	bundle.AddReturnDetail(rd2)

	clh := mockCashLetterHeader()
	clh.CollectionTypeIndicator = "03"
	cl := NewCashLetter(clh)
	cl.AddBundle(bundle)

	require.NoError(t, cl.Create())
	require.Equal(t, "000000000000001", cl.Bundles[0].Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", cl.Bundles[0].Returns[1].EceInstitutionItemSequenceNumber)
}
