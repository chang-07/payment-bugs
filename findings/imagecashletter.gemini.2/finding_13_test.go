package imagecashletter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding13_CashLetterControlBlankSettlementDateRoundTrip(t *testing.T) {
	// Type 90 CashLetterControl with conditional SettlementDate (positions 58-65) blank.
	line := "900000010000000100000000100000000000000Wells Fargo               0              "
	require.Len(t, line, 80)

	clc := NewCashLetterControl()
	clc.Parse(line)
	require.NoError(t, clc.Validate())
	require.True(t, clc.SettlementDate.IsZero())

	// Omitted SettlementDate must serialize as 8 blanks, not "00010101".
	require.Equal(t, "        ", clc.SettlementDateField())
	serialized := clc.String()
	require.Equal(t, line, serialized)

	// Re-parsing the serialized record must still pass validation.
	reparsed := NewCashLetterControl()
	reparsed.Parse(serialized)
	require.NoError(t, reparsed.Validate())
}
