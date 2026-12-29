package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding21_CashLetterControlBlankSettlementDateRoundTrip(t *testing.T) {
	// Positions 58-65 (SettlementDate) are blank (8 spaces), valid since SettlementDate is optional.
	line := "900000010000000100000000100000000000000Wells Fargo               0              "
	require.Len(t, line, 80)

	clc := NewCashLetterControl()
	clc.Parse(line)
	require.NoError(t, clc.Validate())
	require.True(t, clc.SettlementDate.IsZero())

	require.Equal(t, "        ", clc.SettlementDateField())
	require.Equal(t, line, clc.String())
}
