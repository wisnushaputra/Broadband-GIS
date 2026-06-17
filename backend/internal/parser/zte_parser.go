package parser

import (
	"log"
	"strings"
)

// ZTEParser parses ONU status output from ZTE C320/C300 OLT devices
type ZTEParser struct{}

// NewZTEParser creates a new ZTE parser instance
func NewZTEParser() *ZTEParser {
	return &ZTEParser{}
}

// Parse takes raw output from "show gpon onu state gpon-olt_X/X/X" and returns parsed ONU statuses
//
// Example ZTE C320 output:
//
//	OnuIndex  Admin State  OMCC State  Phase State  Channel
//	---------------------------------------------------------
//	1/1/1:1   enable       enable      working      --
//	1/1/1:2   enable       enable      LOS          --
//	1/1/1:3   enable       disable     OffLine      --
//	1/1/1:4   enable       enable      DyingGasp    --
func (p *ZTEParser) Parse(ponName, rawOutput string) []ONUStatus {
	results := make([]ONUStatus, 0)

	lines := strings.Split(rawOutput, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines, headers, and separator lines
		if line == "" || strings.HasPrefix(line, "OnuIndex") || strings.HasPrefix(line, "---") {
			continue
		}

		status := p.parseLine(ponName, line)
		if status != nil {
			results = append(results, *status)
		}
	}

	return results
}

// parseLine parses a single line of ZTE ONU state output
//
// Expected format: "1/1/1:13  enable  enable  working  --"
// Fields are whitespace-separated
func (p *ZTEParser) parseLine(ponName, line string) *ONUStatus {
	fields := strings.Fields(line)

	// We need at least 4 fields: OnuIndex, AdminState, OMCCState, PhaseState
	if len(fields) < 4 {
		return nil
	}

	onuIndex := fields[0]

	// Validate that the index looks like a PON:ONU format (e.g. "1/1/1:13")
	if !strings.Contains(onuIndex, ":") {
		return nil
	}

	// Extract PON name and ONU ID from index (e.g., 1/1/1:13 -> PON 1/1/1, ONU 13)
	parts := strings.SplitN(onuIndex, ":", 2)
	if len(parts) != 2 {
		return nil
	}
	actualPonName := parts[0]
	actualPonName = strings.TrimPrefix(actualPonName, "gpon-onu_")
	actualPonName = strings.TrimPrefix(actualPonName, "epon-onu_")
	onuID := parts[1]

	adminState := fields[1]
	omccState := fields[2]
	phaseState := fields[3]

	mappedStatus := MapStatus(phaseState)

	log.Printf("[ZTE Parser] PON %s ONU %s: %s → %s", actualPonName, onuID, phaseState, mappedStatus)

	return &ONUStatus{
		PONName:    actualPonName,
		ONUIndex:   onuIndex,
		ONUID:      onuID,
		AdminState: adminState,
		OMCCState:  omccState,
		PhaseState: phaseState,
		Status:     mappedStatus,
	}
}

// ParseMultiple parses outputs from multiple PON ports at once
// The key is PON name, value is the raw command output
func (p *ZTEParser) ParseMultiple(outputs map[string]string) []ONUStatus {
	allResults := make([]ONUStatus, 0)

	for ponName, output := range outputs {
		results := p.Parse(ponName, output)
		allResults = append(allResults, results...)
	}

	log.Printf("[ZTE Parser] Parsed %d ONU statuses from %d PON ports", len(allResults), len(outputs))
	return allResults
}
