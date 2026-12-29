package imagecashletter

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Finding 11: File.Create adds only credit items (62) to TotalRecordCount and
// never counts credit records (61). A file with a credit record therefore has a
// FileControl.TotalRecordCount that does not match the records written.
func TestFinding11FileControlCountsCreditRecords(t *testing.T) {
	bs, err := os.ReadFile("test/testdata/creditRecord61.icl")
	if err != nil {
		t.Fatal(err)
	}
	f, err := NewReader(bytes.NewReader(bs), ReadVariableLineLengthOption()).Read()
	if err != nil {
		t.Fatalf("precondition: Read credit fixture: %v", err)
	}
	if len(f.CashLetters) == 0 || len(f.CashLetters[0].Credits) == 0 {
		t.Fatal("precondition: fixture has no credit (61) record")
	}

	if err := f.Create(); err != nil {
		t.Fatalf("Create() error: %v", err)
	}

	var out bytes.Buffer
	if err := NewWriter(&out).Write(&f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	records := len(strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"))
	if records != f.Control.TotalRecordCount {
		t.Errorf("file contains %d records but FileControl.TotalRecordCount = %d", records, f.Control.TotalRecordCount)
	}
}
