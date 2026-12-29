package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// A CTX entry carries many Addenda05 records. The Iterator must return such an
// entry once, with all of its addenda attached, not once per addenda record
// (which would double count the payment).
func TestFinding05_IteratorReturnsEntryWithManyAddendaOnce(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = CTX
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "ACH CTX"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	newEntry := func(seq, amount, addenda int) *EntryDetail {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "744-5678-99"
		ed.Amount = amount
		ed.IdentificationNumber = "45689033"
		ed.SetCATXAddendaRecords(addenda)
		ed.SetCATXReceivingCompany("Receiver Company")
		ed.SetTraceNumber(bh.ODFIIdentification, seq)
		ed.AddendaRecordIndicator = 0
		for i := 0; i < addenda; i++ {
			a := NewAddenda05()
			a.PaymentRelatedInformation = "Remittance data"
			ed.AddAddenda05(a)
			ed.AddendaRecordIndicator = 1
		}
		return ed
	}

	batch := NewBatchCTX(bh)
	batch.AddEntry(newEntry(1, 1000, 2))
	batch.AddEntry(newEntry(2, 2000, 1))
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260114"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	file.SetHeader(fh)
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	iter := NewIterator(bytes.NewReader(buf.Bytes()))

	var entries []*EntryDetail
	total := 0
	for {
		bh, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if bh == nil && ed == nil {
			break
		}
		entries = append(entries, ed)
		total += ed.Amount
	}

	require.Len(t, entries, 2)
	require.Equal(t, "121042880000001", entries[0].TraceNumber)
	require.Len(t, entries[0].Addenda05, 2)
	require.Equal(t, "121042880000002", entries[1].TraceNumber)
	require.Len(t, entries[1].Addenda05, 1)
	require.Equal(t, 3000, total)
}
