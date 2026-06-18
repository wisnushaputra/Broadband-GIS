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
func (p *ZTEParser) Parse(ponName, rawOutput string) []ONUStatus {
	results := make([]ONUStatus, 0)

	lines := strings.Split(rawOutput, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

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

func (p *ZTEParser) parseLine(ponName, line string) *ONUStatus {
	fields := strings.Fields(line)

	if len(fields) < 4 {
		return nil
	}

	onuIndex := fields[0]

	if !strings.Contains(onuIndex, ":") {
		return nil
	}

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
