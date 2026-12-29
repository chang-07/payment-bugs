package ach

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Records found after the file control record are rejected, for ADV files as well.
func TestFinding11_ADVRecordsAfterFileControl(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/adv.ach")
	require.NoError(t, err)

	var base, batchRecords []string
	for _, line := range strings.Split(strings.TrimSpace(string(bs)), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "9999") {
			continue // padding
		}
		base = append(base, line)
		switch line[:1] {
		case "5", "6", "7", "8":
			batchRecords = append(batchRecords, line)
		}
	}

	// the file as is can be read
	file, err := NewReader(strings.NewReader(strings.Join(base, "\n") + "\n")).Read()
	require.NoError(t, err)
	require.Len(t, file.Batches, 1)

	// a second batch appended after the file control must be rejected
	input := strings.Join(base, "\n") + "\n" + strings.Join(batchRecords, "\n") + "\n"
	_, err = NewReader(strings.NewReader(input)).Read()
	require.Error(t, err)
}
