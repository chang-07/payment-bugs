package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"testing"
)

// finding09File builds a file with one check carrying base64 image data
// whose LengthImageData is the decoded length.
func finding09File(t *testing.T) *File {
	t.Helper()
	f := NewFile().SetHeader(mockFileHeader())
	cl := NewCashLetter(mockCashLetterHeader())
	b := NewBundle(mockBundleHeader())
	cd := mockCheckDetail()
	cd.AddendumCount = 0
	cd.AddImageViewDetail(mockImageViewDetail())
	ivData := mockImageViewData()
	ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("hello, world")))
	ivData.LengthImageData = "0000012"
	cd.AddImageViewData(ivData)
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	b.AddCheckDetail(cd)
	cl.AddBundle(b)
	if err := cl.Create(); err != nil {
		t.Fatalf("CashLetter.Create: %v", err)
	}
	f.AddCashLetter(cl)
	if err := f.Create(); err != nil {
		t.Fatalf("File.Create: %v", err)
	}
	return f
}

// An image written with EBCDIC encoding and variable line length must read
// back with the same image data as the ASCII variant.
func TestFinding09EbcdicVariableLengthImageRoundTrip(t *testing.T) {
	f := finding09File(t)

	var asciiBuf bytes.Buffer
	if err := NewWriter(&asciiBuf, WriteVariableLineLengthOption()).Write(f); err != nil {
		t.Fatalf("ASCII write: %v", err)
	}
	asciiFile, err := NewReader(bytes.NewReader(asciiBuf.Bytes()), ReadVariableLineLengthOption()).Read()
	if err != nil {
		t.Fatalf("precondition: ASCII variable-length read: %v", err)
	}
	want := asciiFile.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData

	var ebcdicBuf bytes.Buffer
	if err := NewWriter(&ebcdicBuf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption()).Write(f); err != nil {
		t.Fatalf("EBCDIC write: %v", err)
	}
	got, err := NewReader(bytes.NewReader(ebcdicBuf.Bytes()), ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()).Read()
	if err != nil {
		t.Fatalf("EBCDIC variable-length read of a file written by this library failed: %v", err)
	}
	gotData := got.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData
	if !bytes.Equal(gotData, want) {
		t.Errorf("EBCDIC image data = %q, want %q", gotData, want)
	}
}
