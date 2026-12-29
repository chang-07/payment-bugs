package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// CashLetter.Create rebuilds the CashLetterControl and keeps the caller's ECEInstitutionName,
// but silently replaces the caller's SettlementDate with time.Now().
func TestFinding07_CashLetterCreateKeepsSettlementDate(t *testing.T) {
	settlement := time.Date(2018, time.September, 5, 0, 0, 0, 0, time.UTC)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	clc := NewCashLetterControl()
	clc.ECEInstitutionName = "Wells Fargo"
	clc.SettlementDate = settlement
	cl.SetControl(clc)

	require.NoError(t, cl.Create())
	require.Equal(t, "Wells Fargo", cl.GetControl().ECEInstitutionName)
	require.Equal(t, "20180905", cl.GetControl().SettlementDateField())
}
