package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// An entry with several addenda records must be returned once by the
// Iterator, carrying all of its addenda.
func TestFinding05_IteratorEntryWithMultipleAddenda(t *testing.T) {
	bh := mockBatchCTXHeader()
	bh.EffectiveEntryDate = "260105"
	batch := NewBatchCTX(bh)

	e1 := mockCTXEntryDetail()
	e1.SetCATXAddendaRecords(2)
	e1.AddendaRecordIndicator = 1
	a1 := mockAddenda05()
	a1.SequenceNumber = 1
	a2 := mockAddenda05()
	a2.SequenceNumber = 2
	a2.PaymentRelatedInformation = "Second addenda"
	e1.AddAddenda05(a1)
	e1.AddAddenda05(a2)
	batch.AddEntry(e1)

	e2 := mockCTXEntryDetail()
	e2.SetTraceNumber(bh.ODFIIdentification, 2)
	e2.AddendaRecordIndicator = 1
	e2.AddAddenda05(mockAddenda05())
	batch.AddEntry(e2)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(staticFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	iter := NewIterator(bytes.NewReader(buf.Bytes()))
	var got []*EntryDetail
	for {
		_, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if ed == nil {
			break
		}
		got = append(got, ed)
		require.Less(t, len(got), 10)
	}

	require.Len(t, got, 2)
	require.Equal(t, e1.TraceNumber, got[0].TraceNumber)
	require.Len(t, got[0].Addenda05, 2)
	require.Equal(t, e2.TraceNumber, got[1].TraceNumber)
	require.Len(t, got[1].Addenda05, 1)
}
