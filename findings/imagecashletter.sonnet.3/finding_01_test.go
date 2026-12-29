package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CashLetter.build numbers check items 1,2,3,... when no sequence number is set, but it never
// increments the sequence number for return items, so every return gets sequence number 1.
func TestFinding01_CashLetterBuildIncrementsReturnItemSequenceNumbers(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.AddendumCount = 0
		rd.EceInstitutionItemSequenceNumber = ""
		b.AddReturnDetail(rd)
	}
	cl.AddBundle(b)
	require.NoError(t, cl.build())

	require.Len(t, b.Returns, 3)
	for i, rd := range b.Returns {
		require.Equal(t, i+1, rd.parseNumField(rd.EceInstitutionItemSequenceNumber),
			"return %d should get sequence number %d, got %q", i, i+1, rd.EceInstitutionItemSequenceNumber)
	}
}
