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

	results := parser.Parse("1/1/1", rawOutput)

	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}

	tests := []struct {
		index      int
		onuID      string
		phaseState string
		status     string
	}{
		{0, "1", "working", "ONLINE"},
		{1, "2", "LOS", "LOS"},
		{2, "3", "OffLine", "OFFLINE"},
		{3, "4", "DyingGasp", "DYING_GASP"},
		{4, "5", "working", "ONLINE"},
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
	}
}

func TestZTEParser_EmptyOutput(t *testing.T) {
	parser := NewZTEParser()
	results := parser.Parse("1/1/1", "")
	if len(results) != 0 {
		t.Fatalf("expected 0 results for empty output, got %d", len(results))
	}
}

func TestZTEParser_HeaderOnly(t *testing.T) {
	parser := NewZTEParser()
	rawOutput := `OnuIndex  Admin State  OMCC State  Phase State  Channel
---------------------------------------------------------`
	results := parser.Parse("1/1/1", rawOutput)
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
