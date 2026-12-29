package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An IAT Entry Detail's OFAC screening indicators must survive parsing.
func TestFinding03_IATEntryDetailParseKeepsOFACIndicators(t *testing.T) {
	ed := NewIATEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.AddendaRecords = 7
	ed.Amount = 100000
	ed.DFIAccountNumber = "123456789"
	ed.OFACScreeningIndicator = "1"
	ed.SecondaryOFACScreeningIndicator = "0"
	ed.TraceNumber = "121042880000001"
	line := ed.String()
	require.Len(t, line, 94)
	require.Equal(t, "1", line[76:77])
	require.Equal(t, "0", line[77:78])

	parsed := NewIATEntryDetail()
	parsed.Parse(line)
	require.Equal(t, "1", parsed.OFACScreeningIndicator)
	require.Equal(t, "0", parsed.SecondaryOFACScreeningIndicator)
	require.Equal(t, line, parsed.String())
}
