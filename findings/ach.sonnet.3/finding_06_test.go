package ach

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// CustomReturnCodes must be honored for the Addenda99 record of an ADV return entry.
func TestFinding06_ADVAddenda99HonorsCustomReturnCodes(t *testing.T) {
	opts := &ValidateOpts{CustomReturnCodes: true}

	batch := NewBatchADV(mockBatchADVHeader())
	entry := mockADVEntryDetail()
	entry.AddendaRecordIndicator = 1
	entry.Category = CategoryReturn
	a99 := mockAddenda99()
	a99.ReturnCode = "R97"
	a99.SetValidation(opts)
	entry.Addenda99 = a99
	batch.AddADVEntry(entry)
	batch.SetValidation(opts)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetValidation(opts)
	file.SetHeader(mockFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))
	require.Contains(t, buf.String(), "799R97")

	r := NewReader(strings.NewReader(buf.String()))
	r.SetValidation(opts)
	read, err := r.Read()
	require.NoError(t, err)
	require.Len(t, read.Batches, 1)
	require.Equal(t, "R97", read.Batches[0].GetADVEntries()[0].Addenda99.ReturnCode)
}
