package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// CashLetter.build creates a brand new CashLetterControl (SettlementDate defaults to time.Now) and only copies
// ECEInstitutionName from the existing control, so a caller supplied SettlementDate is silently replaced.
func TestFinding12_CashLetterCreateKeepsSettlementDate(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)

	settlement := time.Date(2031, time.March, 4, 0, 0, 0, 0, time.UTC)
	cl.CashLetterControl.SettlementDate = settlement
	cl.CashLetterControl.ECEInstitutionName = "Wells Fargo"

	require.NoError(t, cl.Create())

	require.Equal(t, "Wells Fargo", cl.CashLetterControl.ECEInstitutionName)
	require.Equal(t, "20310304", cl.CashLetterControl.SettlementDateField())
}
