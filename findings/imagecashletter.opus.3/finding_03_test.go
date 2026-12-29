package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CashLetter.build never increments the return item sequence number, so every
// ReturnDetail in a bundle gets EceInstitutionItemSequenceNumber 1.
func TestFinding03_ReturnSequenceNumbersIncrement(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	for i := 0; i < 3; i++ {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = ""
		rd.AddendumCount = 0
		b.AddReturnDetail(rd)
	}
	cl.AddBundle(b)
	require.NoError(t, cl.Create())

	require.Equal(t, "000000000000001", b.Returns[0].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000002", b.Returns[1].EceInstitutionItemSequenceNumber)
	require.Equal(t, "000000000000003", b.Returns[2].EceInstitutionItemSequenceNumber)
}
