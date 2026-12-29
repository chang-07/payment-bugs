package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Finding 12: CashLetter.build replaces CashLetterControl with a new record that copies only
// ECEInstitutionName, so a user-supplied SettlementDate is overwritten with the current date.
func TestFinding12_CashLetterCreatePreservesSettlementDate(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	cl.CashLetterControl = mockCashLetterControl()
	cl.CashLetterControl.SettlementDate = time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	cl.AddBundle(mockBundleChecks(t))

	require.NoError(t, cl.Create())
	require.Equal(t, "20200102", cl.CashLetterControl.SettlementDate.Format("20060102"))
}
