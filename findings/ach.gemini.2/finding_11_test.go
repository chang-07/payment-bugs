package ach

import (
	"testing"
)

func TestFinding11_SegmentFileADVDoesNotShareBatchHeader(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	newADVEntry := func(txCode, seq int) *ADVEntryDetail {
		e := NewADVEntryDetail()
		e.TransactionCode = txCode
		e.SetRDFI("231380104")
		e.DFIAccountNumber = "123456789"
		e.Amount = 10000
		e.AdviceRoutingNumber = "121042882"
		e.IndividualName = "Receiver Bank"
		e.ACHOperatorRoutingNumber = "01100001"
		e.JulianDay = 15
		e.SequenceNumber = seq
		return e
	}

	newADVHeader := func(num int) *BatchHeader {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "ACH Operator"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "ADVICE"
		bh.EffectiveEntryDate = "260115"
		bh.OriginatorStatusCode = 0
		bh.ODFIIdentification = "12104288"
		bh.BatchNumber = num
		return bh
	}

	// Batch 1: debit only -> becomes batch 1 in debitFile
	b1 := NewBatchADV(newADVHeader(1))
	b1.AddADVEntry(newADVEntry(DebitForCreditsOriginated, 1))
	if err := b1.Create(); err != nil {
		t.Fatalf("b1.Create() failed: %v", err)
	}

	// Batch 2: mixed credit + debit -> becomes batch 1 in creditFile and batch 2 in debitFile
	b2 := NewBatchADV(newADVHeader(2))
	b2.AddADVEntry(newADVEntry(CreditForDebitsOriginated, 1))
	b2.AddADVEntry(newADVEntry(DebitForCreditsOriginated, 2))
	if err := b2.Create(); err != nil {
		t.Fatalf("b2.Create() failed: %v", err)
	}

	file := NewFile()
	file.SetHeader(fh)
	file.AddBatch(b1)
	file.AddBatch(b2)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile() failed: %v", err)
	}

	if len(creditFile.Batches) != 1 || len(debitFile.Batches) != 2 {
		t.Fatalf("unexpected batch counts: credit=%d debit=%d", len(creditFile.Batches), len(debitFile.Batches))
	}

	// Because debitFile.Create() assigns BatchNumber=2 to its second batch, sharing the
	// BatchHeader pointer mutates creditFile's BatchHeader.BatchNumber to 2 while its
	// ADVControl.BatchNumber stays 1.
	cb := creditFile.Batches[0]
	if cb.GetHeader().BatchNumber != cb.GetADVControl().BatchNumber {
		t.Errorf("creditFile batch header BatchNumber (%d) != ADVControl BatchNumber (%d)",
			cb.GetHeader().BatchNumber, cb.GetADVControl().BatchNumber)
	}
	if err := cb.Validate(); err != nil {
		t.Errorf("creditFile ADV batch should validate after SegmentFile, got: %v", err)
	}
}
