package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// IAT return Addenda99: positions 36-45 are the payment amount (10 chars) and
// 46-79 are the addenda information (34 chars). IATAddendaInformationField must
// not include the last digit of the amount.
func TestFinding02_IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000012345")
	a.IATAddendaInformation("REFUND FOR ORDER")

	require.Equal(t, 12345, a.IATPaymentAmountField())
	require.Equal(t, a.alphaField("REFUND FOR ORDER", 34), a.IATAddendaInformationField())
}
