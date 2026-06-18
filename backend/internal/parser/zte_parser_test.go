package parser

import (
	"testing"
)

func TestZTEParser_Parse(t *testing.T) {
	parser := NewZTEParser()

	rawOutput := `OnuIndex  Admin State  OMCC State  Phase State  Channel
---------------------------------------------------------
1/1/1:1   enable       enable      working      --
1/1/1:2   enable       enable      LOS          --
1/1/1:3   enable       disable     OffLine      --
1/1/1:4   enable       enable      DyingGasp    --
1/1/1:5   enable       enable      working      --`

	rawSignals := `ONU              Rx Power(dBm) Tx Power(dBm) Attenuation(dB)
-------------------------------------------------------------
gpon-onu_1/1/1:1  -18.42        2.15          20.57
gpon-onu_1/1/1:2  -28.10        1.80          30.27
gpon-onu_1/1/1:3  N/A           N/A           N/A
gpon-onu_1/1/1:4  -32.00        -             -
gpon-onu_1/1/1:5  -19.10        1.90          21.00`

	results := parser.Parse("1/1/1", rawOutput, rawSignals)

	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}

	tests := []struct {
		index      int
		onuID      string
		phaseState string
		status     string
		rx         float64
		tx         float64
	}{
		{0, "1", "working", "ONLINE", -18.42, 2.15},
		{1, "2", "LOS", "LOS", -28.10, 1.80},
		{2, "3", "OffLine", "OFFLINE", 0, 0},
		{3, "4", "DyingGasp", "DYING_GASP", -32.00, 0},
		{4, "5", "working", "ONLINE", -19.10, 1.90},
	}

	for _, tt := range tests {
		r := results[tt.index]
		if r.ONUID != tt.onuID {
			t.Errorf("result[%d] ONUID = %s, want %s", tt.index, r.ONUID, tt.onuID)
		}
		if r.PhaseState != tt.phaseState {
			t.Errorf("result[%d] PhaseState = %s, want %s", tt.index, r.PhaseState, tt.phaseState)
		}
		if r.Status != tt.status {
			t.Errorf("result[%d] Status = %s, want %s", tt.index, r.Status, tt.status)
		}
		if r.PONName != "1/1/1" {
			t.Errorf("result[%d] PONName = %s, want 1/1/1", tt.index, r.PONName)
		}
		if r.RxPower != tt.rx {
			t.Errorf("result[%d] RxPower = %f, want %f", tt.index, r.RxPower, tt.rx)
		}
		if r.TxPower != tt.tx {
			t.Errorf("result[%d] TxPower = %f, want %f", tt.index, r.TxPower, tt.tx)
		}
	}
}

func TestZTEParser_EmptyOutput(t *testing.T) {
	parser := NewZTEParser()
	results := parser.Parse("1/1/1", "", "")
	if len(results) != 0 {
		t.Fatalf("expected 0 results for empty output, got %d", len(results))
	}
}

func TestZTEParser_HeaderOnly(t *testing.T) {
	parser := NewZTEParser()
	rawOutput := `OnuIndex  Admin State  OMCC State  Phase State  Channel
---------------------------------------------------------`
	results := parser.Parse("1/1/1", rawOutput, "")
	if len(results) != 0 {
		t.Fatalf("expected 0 results for header-only output, got %d", len(results))
	}
}

func TestMapStatus(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"working", "ONLINE"},
		{"LOS", "LOS"},
		{"los", "LOS"},
		{"DyingGasp", "DYING_GASP"},
		{"OffLine", "OFFLINE"},
		{"offline", "OFFLINE"},
		{"unknown_value", "OFFLINE"}, // unknown defaults to OFFLINE
	}

	for _, tt := range tests {
		result := MapStatus(tt.input)
		if result != tt.expected {
			t.Errorf("MapStatus(%s) = %s, want %s", tt.input, result, tt.expected)
		}
	}
}
