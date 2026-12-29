package ach

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateOpts.CustomReturnCodes must be honored for ADV return entries
// read by the Reader, as it is for domestic return entries.
func TestFinding11_ReaderADVAddenda99CustomReturnCodes(t *testing.T) {
	entry := mockADVEntryDetail()
	entry.AddendaRecordIndicator = 1
	entry.Category = CategoryReturn
	entry.Addenda99 = mockAddenda99()

	batch := NewBatchADV(mockBatchADVHeader())
	batch.AddADVEntry(entry)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(staticFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	contents := buf.String()
	require.Equal(t, 1, strings.Count(contents, "799R07"))
	bs := []byte(strings.Replace(contents, "799R07", "799R97", 1))

	// Without the option R97 is rejected
	_, err := NewReader(bytes.NewReader(bs)).Read()
	require.Error(t, err)

	r := NewReader(bytes.NewReader(bs))
	r.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	out, err := r.Read()
	require.NoError(t, err)
	require.Len(t, out.Batches, 1)

	entries := out.Batches[0].GetADVEntries()
	require.Len(t, entries, 1)
	require.NotNil(t, entries[0].Addenda99)
	require.Equal(t, "R97", entries[0].Addenda99.ReturnCode)
}
