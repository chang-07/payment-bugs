package ach

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The Iterator must return each entry exactly once, with all of its addenda records.
func TestFinding09_IteratorEntryWithMultipleAddenda(t *testing.T) {
	batch := NewBatchCTX(mockBatchCTXHeader())
	entry := mockCTXEntryDetail()
	entry.SetCATXAddendaRecords(3)
	for i := 0; i < 3; i++ {
		a := mockAddenda05()
		a.PaymentRelatedInformation = "ADDENDA " + string(rune('A'+i))
		entry.AddAddenda05(a)
	}
	entry.AddendaRecordIndicator = 1
	batch.AddEntry(entry)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	iter := NewIterator(strings.NewReader(buf.String()))
	var entries []*EntryDetail
	for {
		bh, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if bh == nil && ed == nil {
			break
		}
		entries = append(entries, ed)
	}
	require.Len(t, entries, 1)
	require.Len(t, entries[0].Addenda05, 3)
}
