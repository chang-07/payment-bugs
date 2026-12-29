package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// CashLetter.build counts CreditItems in CashLetterControl.CashLetterItemsCount (and sets the credit
// total indicator to 1), but File.Create leaves them out of FileControl.TotalItemCount, so the
// file total does not equal the sum of its cash letters.
func TestFinding08_FileControlItemCountMatchesCashLetters(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCreditItem(mockCreditItem())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	sum := 0
	for _, c := range file.CashLetters {
		sum += c.CashLetterControl.CashLetterItemsCount
	}
	require.Equal(t, file.Control.CreditTotalIndicator, file.CashLetters[0].CashLetterControl.CreditTotalIndicator)
	require.Equal(t, sum, file.Control.TotalItemCount)
}
