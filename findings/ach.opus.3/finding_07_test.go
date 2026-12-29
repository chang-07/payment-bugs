package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Reading an ADV return (Addenda99 on an ADV entry) with
// ValidateOpts.CustomReturnCodes must accept a non-standard return code.
func TestFinding07_ADVReturnHonorsCustomReturnCodes(t *testing.T) {
	opts := &ValidateOpts{CustomReturnCodes: true}

	b := NewBatchADV(mockBatchADVHeader())
	e := mockADVEntryDetail()
	e.AddendaRecordIndicator = 1
	a := mockAddenda99()
	a.ReturnCode = "R97"
	a.SetValidation(opts)
	e.Addenda99 = a
	e.Category = CategoryReturn
	b.AddADVEntry(e)
	b.SetValidation(opts)
	require.NoError(t, b.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddBatch(b)
	require.NoError(t, f.Create())

	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.BypassValidation = true
	require.NoError(t, w.Write(f))

	r := NewReader(bytes.NewReader(buf.Bytes()))
	r.SetValidation(opts)
	read, err := r.Read()
	require.NoError(t, err)

	require.Len(t, read.Batches, 1)
	advEntries := read.Batches[0].GetADVEntries()
	require.Len(t, advEntries, 1)
	require.NotNil(t, advEntries[0].Addenda99)
	require.Equal(t, "R97", advEntries[0].Addenda99.ReturnCode)
}
