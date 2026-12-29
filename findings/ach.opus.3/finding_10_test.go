package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// The Iterator must return each entry once, with all of its addenda records.
func TestFinding10_IteratorEntryWithManyAddenda(t *testing.T) {
	b := NewBatchCTX(mockBatchCTXHeader())
	e := mockCTXEntryDetail()
	e.SetCATXAddendaRecords(2)
	e.SetCATXReceivingCompany("Receiver Company")
	a1 := NewAddenda05()
	a1.PaymentRelatedInformation = "first addenda"
	a2 := NewAddenda05()
	a2.PaymentRelatedInformation = "second addenda"
	e.AddAddenda05(a1)
	e.AddAddenda05(a2)
	e.AddendaRecordIndicator = 1
	b.AddEntry(e)
	require.NoError(t, b.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddBatch(b)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(f))

	iter := NewIterator(bytes.NewReader(buf.Bytes()))
	var got []*EntryDetail
	for {
		_, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if ed == nil {
			break
		}
		got = append(got, ed)
	}

	require.Len(t, got, 1)
	require.Len(t, got[0].Addenda05, 2)
	require.Equal(t, "first addenda", got[0].Addenda05[0].PaymentRelatedInformation)
	require.Equal(t, "second addenda", got[0].Addenda05[1].PaymentRelatedInformation)
}
