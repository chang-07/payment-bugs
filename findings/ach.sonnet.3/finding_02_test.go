package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// IAT return Addenda99 carries a 10 digit payment amount followed by 34 characters of
// addenda information. The getter must not leak the last digit of the amount.
func TestFinding02_Addenda99IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000012345")
	a.IATAddendaInformation("HELLO")
	require.Equal(t, 12345, a.IATPaymentAmountField())
	require.Equal(t, "HELLO"+strings.Repeat(" ", 29), a.IATAddendaInformationField())
}
