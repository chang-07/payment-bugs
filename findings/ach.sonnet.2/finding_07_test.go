package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The iterator returns each entry once, with all of its addenda attached.
func TestFinding07_IteratorEntryWithTwoAddenda(t *testing.T) {
	ctx := mockBatchCTX(t)
	entry := ctx.GetEntries()[0]
	require.Len(t, entry.Addenda05, 1)
	second := NewAddenda05()
	second.PaymentRelatedInformation = "SECOND ADDENDA"
	entry.AddAddenda05(second)
	entry.SetCATXAddendaRecords(2)
	entry.AddendaRecordIndicator = 1
	require.NoError(t, ctx.Create())
	require.Len(t, ctx.GetEntries()[0].Addenda05, 2)

	file := NewFile()
	file.SetHeader(mockFilePPD(t).Header)
	file.AddBatch(ctx)
	require.NoError(t, file.Create())

	var sb strings.Builder
	require.NoError(t, NewWriter(&sb).Write(file))

	it := NewIterator(strings.NewReader(sb.String()))
	var count int
	var last *EntryDetail
	for {
		_, ed, err := it.NextEntry()
		require.NoError(t, err)
		if ed == nil {
			break
		}
		last = ed
		count++
		if count > 5 {
			break
		}
	}
	require.Equal(t, 1, count)
	require.NotNil(t, last)
	require.Len(t, last.Addenda05, 2)
}
