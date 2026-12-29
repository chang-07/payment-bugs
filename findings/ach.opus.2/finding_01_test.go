package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TRC/XCK: Process Control Field is IndividualName positions 1-6 and the
// Item Research Number is positions 7-22. ItemResearchNumber() must read
// starting at the 7th character, not the 8th.
func TestFinding01_ItemResearchNumberReadsPositions7To22(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("182726")

	require.Equal(t, "CHECK1", ed.ProcessControlField())
	require.Equal(t, "182726", ed.ItemResearchNumber())
}

func TestFinding01_SingleCharItemResearchNumberIsAccepted(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = TRC
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "ACH TRC"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "744-5678-99"
	ed.Amount = 250000
	ed.IdentificationNumber = "45689033"
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("7")
	ed.SetItemTypeIndicator("01")
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	require.Equal(t, "7", ed.ItemResearchNumber())

	batch := NewBatchTRC(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())
}
