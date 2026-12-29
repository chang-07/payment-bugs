package imagecashletter

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// Finding 16: Writer with WriteEbcdicEncodingOption writes base64 image data without
// decoding it, but computes the record length from the decoded image.
//
// With ASCII output the base64 text in ImageViewData.ImageData is decoded and the image
// bytes are written. With EBCDIC output the base64 text itself is written, while the
// 4 byte length prefix still describes the decoded record. The file cannot be read back.

func f16ImageFile(t *testing.T) *File {
	t.Helper()
	return f16ForwardFile(t, func(_ *CashLetter, b *Bundle) {
		cd := b.Checks[0]

		ivDetail := NewImageViewDetail()
		ivDetail.ImageIndicator = 1
		ivDetail.ImageCreatorRoutingNumber = "031300012"
		ivDetail.ImageCreatorDate = f16Date()
		ivDetail.ImageViewFormatIndicator = "00"
		ivDetail.ImageViewCompressionAlgorithm = "00"
		ivDetail.ImageViewDataSize = "0000000"
		ivDetail.ViewDescriptor = "00"
		ivDetail.DigitalSignatureMethod = "00"
		ivDetail.OverrideIndicator = "0"
		cd.AddImageViewDetail(ivDetail)

		ivData := NewImageViewData()
		ivData.EceInstitutionRoutingNumber = "121042882"
		ivData.BundleBusinessDate = f16Date()
		ivData.CycleNumber = "1"
		ivData.LengthImageReferenceKey = "0000"
		ivData.LengthDigitalSignature = "0"
		ivData.LengthImageData = "0000012"
		ivData.ImageData = []byte(base64.StdEncoding.EncodeToString([]byte("hello, world")))
		cd.AddImageViewData(ivData)
	}, 100000)
}

func f16ReadImage(t *testing.T, w []WriterOption, r []ReaderOption) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf, w...).Write(f16ImageFile(t)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	file, err := NewReader(bytes.NewReader(buf.Bytes()), r...).Read()
	if err != nil {
		return "", err
	}
	return string(file.CashLetters[0].Bundles[0].Checks[0].ImageViewData[0].ImageData), nil
}

func TestFinding16_EbcdicWriterBase64Image(t *testing.T) {
	// reference: ASCII output
	got, err := f16ReadImage(t,
		[]WriterOption{WriteVariableLineLengthOption()},
		[]ReaderOption{ReadVariableLineLengthOption()})
	if err != nil {
		t.Fatalf("setup: ASCII file cannot be read back: %v", err)
	}
	if got != "hello, world" {
		t.Fatalf("setup: ASCII image = %q, want %q", got, "hello, world")
	}

	got, err = f16ReadImage(t,
		[]WriterOption{WriteVariableLineLengthOption(), WriteEbcdicEncodingOption()},
		[]ReaderOption{ReadVariableLineLengthOption(), ReadEbcdicEncodingOption()})
	if err != nil {
		t.Fatalf("EBCDIC file written by Writer cannot be read back: %v", err)
	}
	if got != "hello, world" {
		t.Errorf("EBCDIC image = %q, want %q", got, "hello, world")
	}
}

func f16Date() time.Time { return time.Date(2024, 3, 5, 13, 45, 0, 0, time.UTC) }

func f16FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.StandardLevel = "35"
	fh.TestFileIndicator = "T"
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = f16Date()
	fh.FileCreationTime = f16Date()
	fh.ResendIndicator = "N"
	fh.ImmediateDestinationName = "Citadel"
	fh.ImmediateOriginName = "Wells Fargo"
	fh.CountryCode = "US"
	return fh
}

func f16CashLetterHeader(id, collectionType string) *CashLetterHeader {
	clh := NewCashLetterHeader()
	clh.CollectionTypeIndicator = collectionType
	clh.DestinationRoutingNumber = "231380104"
	clh.ECEInstitutionRoutingNumber = "121042882"
	clh.CashLetterBusinessDate = f16Date()
	clh.CashLetterCreationDate = f16Date()
	clh.CashLetterCreationTime = f16Date()
	clh.RecordTypeIndicator = "I"
	clh.DocumentationTypeIndicator = "G"
	clh.CashLetterID = id
	clh.OriginatorContactName = "Contact Name"
	clh.OriginatorContactPhoneNumber = "5558675552"
	if collectionType == "03" {
		clh.ReturnsIndicator = "R"
	}
	return clh
}

func f16BundleHeader(collectionType string) *BundleHeader {
	bh := NewBundleHeader()
	bh.CollectionTypeIndicator = collectionType
	bh.DestinationRoutingNumber = "231380104"
	bh.ECEInstitutionRoutingNumber = "121042882"
	bh.BundleBusinessDate = f16Date()
	bh.BundleCreationDate = f16Date()
	bh.BundleID = "9999"
	bh.BundleSequenceNumber = "1"
	bh.CycleNumber = "01"
	return bh
}

func f16Check(amount int) *CheckDetail {
	cd := NewCheckDetail()
	cd.AuxiliaryOnUs = "123456789"
	cd.PayorBankRoutingNumber = "03130001"
	cd.PayorBankCheckDigit = "2"
	cd.OnUs = "5558881"
	cd.ItemAmount = amount
	cd.EceInstitutionItemSequenceNumber = ""
	cd.DocumentationTypeIndicator = "G"
	cd.ReturnAcceptanceIndicator = "D"
	cd.MICRValidIndicator = 1
	cd.BOFDIndicator = "Y"
	cd.AddendumCount = 0
	cd.CorrectionIndicator = 0
	cd.ArchiveTypeIndicator = "B"
	return cd
}

func f16Return(amount int) *ReturnDetail {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = amount
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.ForwardBundleDate = f16Date()
	rd.EceInstitutionItemSequenceNumber = ""
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	rd.TimesReturned = 0
	return rd
}

// f16ForwardFile builds a file with one forward cash letter holding one bundle with the given checks.
// The mutate callback (optional) can add records to the cash letter before it is built.
func f16ForwardFile(t *testing.T, mutate func(cl *CashLetter, b *Bundle), amounts ...int) *File {
	t.Helper()
	file := NewFile().SetHeader(f16FileHeader())
	b := NewBundle(f16BundleHeader("01"))
	for _, a := range amounts {
		b.AddCheckDetail(f16Check(a))
	}
	cl := NewCashLetter(f16CashLetterHeader("A1", "01"))
	cl.AddBundle(b)
	if mutate != nil {
		mutate(&cl, b)
	}
	if err := cl.Create(); err != nil {
		t.Fatalf("setup: CashLetter.Create: %v", err)
	}
	file.AddCashLetter(cl)
	if err := file.Create(); err != nil {
		t.Fatalf("setup: File.Create: %v", err)
	}
	return file
}

// f16Lines writes the file as fixed (newline separated) ASCII records.
func f16Lines(t *testing.T, file *File) []string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("setup: Write: %v", err)
	}
	return strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
}
