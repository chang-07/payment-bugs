package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding09_IATEntryDetailParsePreservesOFACIndicators(t *testing.T) {
	ed := NewIATEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("121042882")
	ed.AddendaRecords = 7
	ed.Amount = 100000
	ed.DFIAccountNumber = "1234567890"
	ed.OFACScreeningIndicator = "1"
	ed.SecondaryOFACScreeningIndicator = "0"
	ed.AddendaRecordIndicator = 1
	ed.SetTraceNumber("23138010", 1)

	line := ed.String()
	require.Len(t, line, 94)

	parsed := NewIATEntryDetail()
	parsed.Parse(line)

	require.Equal(t, "1", parsed.OFACScreeningIndicator)
	require.Equal(t, "0", parsed.SecondaryOFACScreeningIndicator)
}
