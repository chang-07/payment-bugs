package imagecashletter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// SettlementDate is conditional (blank in many cash letters). A blank date is parsed to the zero time,
// but SettlementDateField formats the zero time as "00010101", so reading and writing a record changes
// the blank field into an invalid date.
func TestFinding21_CashLetterControlBlankSettlementDateRoundTrip(t *testing.T) {
	clc := mockCashLetterControl()
	line := clc.String()
	line = line[:57] + strings.Repeat(" ", 8) + line[65:]
	require.Len(t, line, 80)

	var parsed CashLetterControl
	parsed.Parse(line)
	require.True(t, parsed.SettlementDate.IsZero())

	require.Equal(t, strings.Repeat(" ", 8), parsed.String()[57:65])
	require.Equal(t, line, parsed.String())
}
