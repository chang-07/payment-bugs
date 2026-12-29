package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The settlement date provided by the caller on the CashLetterControl must not be replaced
// by the current time when the cash letter is built.
func TestFinding12_CashLetterBuildKeepsSettlementDate(t *testing.T) {
	settlement := time.Date(2018, time.September, 5, 0, 0, 0, 0, time.UTC)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	cl.GetControl().SettlementDate = settlement
	require.NoError(t, cl.Create())

	require.Equal(t, "20180905", cl.GetControl().SettlementDateField())
}
