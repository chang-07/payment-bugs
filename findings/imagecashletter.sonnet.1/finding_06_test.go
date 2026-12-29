package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A SettlementDate supplied by the caller on the CashLetterControl must survive building the cash letter.
func TestFinding06_CashLetterCreateKeepsSettlementDate(t *testing.T) {
	bundle := mockBundleChecks(t)
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)

	want := time.Date(2020, time.March, 17, 0, 0, 0, 0, time.UTC)
	cl.GetControl().SettlementDate = want
	require.NoError(t, cl.Create())

	require.Equal(t, "20200317", cl.GetControl().SettlementDateField())
}
