package parse

import (
	"os"
	"testing"
)

func TestDumpParsesAndExtractsSummary(t *testing.T) {
	data, err := os.ReadFile("testdata/sample.dump")
	if err != nil {
		data, err = os.ReadFile("../../testdata/sample.dump")
		if err != nil {
			t.Fatalf("read sample: %v", err)
		}
	}

	rows, s := Dump(string(data), "samples/a.dcm")
	if len(rows) == 0 {
		t.Fatal("expected rows")
	}
	if s.TransferSyntax == "" {
		t.Fatal("expected transfer syntax")
	}
	if s.PatientName == "" {
		t.Fatal("expected patient name")
	}
	if s.Modality == "" {
		t.Fatal("expected modality")
	}
}

func TestRawFallback(t *testing.T) {
	rows, _ := Dump("???", "x.dcm")
	if len(rows) != 1 {
		t.Fatalf("expected 1 row got %d", len(rows))
	}
	if rows[0].Kind != "raw" {
		t.Fatalf("expected raw fallback kind got %s", rows[0].Kind)
	}
}
