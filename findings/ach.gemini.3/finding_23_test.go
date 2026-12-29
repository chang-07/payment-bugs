package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding23_ADVEntryDetailValidateRejectsNonNumericCheckDigit(t *testing.T) {
	ed := NewADVEntryDetail()
	ed.TransactionCode = CreditForDebitsOriginated
	// 12345678 has calculated check digit 0 (3*1+7*2+1*3+3*4+7*5+1*6+3*7+7*8 = 150 -> 0).
	ed.RDFIIdentification = "12345678"
	ed.CheckDigit = "X" // non-numeric check digit must be rejected, not parsed as 0
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 1000
	ed.AdviceRoutingNumber = "121042882"
	ed.IndividualName = "Recipient"
	ed.ACHOperatorRoutingNumber = "12104288"
	ed.JulianDay = 15
	ed.SequenceNumber = 1

	require.Equal(t, 0, CalculateCheckDigit(ed.RDFIIdentificationField()))
	require.Error(t, ed.Validate())
}
