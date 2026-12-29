package imagecashletter

import (
	"bytes"
	"os"
	"testing"
)

// Finding 13: when writing EBCDIC with variable line length, Writer.writeLine
// writes ImageViewData.ImageData as raw bytes, while the length prefix is taken
// from the decoded record (String() decodes base64 image data). For base64 image
// data the EBCDIC output has the wrong length and cannot be read back, while the
// ASCII output of the same file reads correctly.
func TestFinding13EbcdicVariableLengthImageRoundTrip(t *testing.T) {
	ascii := finding13RoundTripImage(t, false)
	ebcdic := finding13RoundTripImage(t, true)
	if string(ascii) != "hello, world" {
		t.Fatalf("precondition: ASCII round trip image = %q, want %q", ascii, "hello, world")
	}
	if string(ebcdic) != string(ascii) {
		t.Errorf("EBCDIC round trip image = %q, want %q", ebcdic, ascii)
	}
}

// finding13RoundTripImage writes the fixture with base64 image data using the
// given encoding and returns the image bytes after reading the file back.
func finding13RoundTripImage(t *testing.T, ebcdic bool) []byte {
	t.Helper()
	bs, err := os.ReadFile("test/testdata/icl-valid.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := FileFromJSON(bs)
	if err != nil {
		t.Fatalf("FileFromJSON: %v", err)
	}
	cd := f.CashLetters[0].Bundles[0].Checks[0]
	if len(cd.ImageViewData) == 0 {
		t.Fatal("precondition: fixture check has no ImageViewData")
	}
	iv := &cd.ImageViewData[0]
	// base64("hello, world") as the image data text
	iv.ImageData = []byte("aGVsbG8sIHdvcmxk")
	iv.LengthImageData = "0000012"

	var wOpts []WriterOption
	var rOpts []ReaderOption
	wOpts = append(wOpts, WriteVariableLineLengthOption())
	rOpts = append(rOpts, ReadVariableLineLengthOption())
	if ebcdic {
		wOpts = append(wOpts, WriteEbcdicEncodingOption())
		rOpts = append(rOpts, ReadEbcdicEncodingOption())
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf, wOpts...).Write(f); err != nil {
		t.Fatalf("Write: %v", err)
	}
	read, err := NewReader(bytes.NewReader(buf.Bytes()), rOpts...).Read()
	if err != nil {
		t.Fatalf("Read (ebcdic=%v) error: %v", ebcdic, err)
	}
	cds := read.CashLetters[0].Bundles[0].Checks
	if len(cds) == 0 || len(cds[0].ImageViewData) == 0 {
		t.Fatal("read back: no image view data")
	}
	return cds[0].ImageViewData[0].ImageData
}
