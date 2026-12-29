package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// IAT returns: Addenda Information holds the Original Forward Entry Payment
// Amount (positions 1-10) followed by 34 characters of addenda information.
// IATAddendaInformationField must start right after the 10 digit amount.
func TestFinding03_Addenda99IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000100000")
	a.IATAddendaInformation("Info")

	require.Equal(t, 100000, a.IATPaymentAmountField())
	require.Equal(t, "Info"+strings.Repeat(" ", 30), a.IATAddendaInformationField())
}
