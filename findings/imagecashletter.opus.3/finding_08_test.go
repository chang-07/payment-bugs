package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// CashLetter.build replaces the CashLetterControl with a fresh record and only
// carries over ECEInstitutionName; a caller-provided SettlementDate is replaced
// by time.Now().
func TestFinding08_CashLetterBuildKeepsSettlementDate(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	settlement := time.Date(2030, time.January, 2, 0, 0, 0, 0, time.UTC)
	cl.CashLetterControl.SettlementDate = settlement

	b := NewBundle(mockBundleHeader())
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	b.AddCheckDetail(cd)
	cl.AddBundle(b)

	require.NoError(t, cl.Create())
	require.Equal(t, "20300102", cl.GetControl().SettlementDateField())
}
