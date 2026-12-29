package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding02_ItemResearchNumberOffByOne(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("123456")
	ed.SetItemResearchNumber("182726")

	require.Equal(t, "123456", ed.ProcessControlField())
	require.Equal(t, "182726", ed.ItemResearchNumber())
}
